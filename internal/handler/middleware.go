package handler

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"onlineedu/pkg/httpx"
)

type contextKey string

const contextRoleKey contextKey = "role"

func getRole(r *http.Request) string {
	v, _ := r.Context().Value(contextRoleKey).(string)
	return v
}

func requireRole(next http.HandlerFunc, roles ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := getRole(r)
		if role == "" {
			httpx.Unauthorized(w, "未授权")
			return
		}
		allowed := false
		for _, rl := range roles {
			if role == rl {
				allowed = true
				break
			}
		}
		if !allowed {
			httpx.Forbidden(w, "权限不足")
			return
		}
		next(w, r)
	}
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			next.ServeHTTP(w, r)
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			httpx.Unauthorized(w, "非法的 Authorization 头")
			return
		}
		token := parts[1]
		if !strings.HasPrefix(token, "role:") {
			httpx.Unauthorized(w, "非法的 token 格式")
			return
		}
		role := strings.TrimPrefix(token, "role:")
		if role != "student" && role != "instructor" && role != "admin" {
			httpx.Unauthorized(w, "非法的角色")
			return
		}
		ctx := context.WithValue(r.Context(), contextRoleKey, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type bucket struct {
	tokens     float64
	lastUpdate time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rps     float64
}

func newRateLimiter(rps float64) *rateLimiter {
	return &rateLimiter{
		buckets: make(map[string]*bucket),
		rps:     rps,
	}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: rl.rps, lastUpdate: time.Now()}
		rl.buckets[key] = b
	}
	now := time.Now()
	elapsed := now.Sub(b.lastUpdate).Seconds()
	b.tokens += elapsed * rl.rps
	if b.tokens > rl.rps {
		b.tokens = rl.rps
	}
	b.lastUpdate = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func rateLimitKey(r *http.Request) string {
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.rateLimiter.allow(rateLimitKey(r)) {
			httpx.Error(w, http.StatusTooManyRequests, 429, "请求过于频繁")
			return
		}
		next.ServeHTTP(w, r)
	})
}

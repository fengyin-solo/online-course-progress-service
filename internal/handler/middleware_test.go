package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// withRole 构造一个已注入指定角色的请求，供角色校验单元测试使用。
func withRole(r *http.Request, role string) *http.Request {
	ctx := context.WithValue(r.Context(), contextRoleKey, role)
	return r.WithContext(ctx)
}

// 以下用例对鉴权中间件、角色校验、限流器进行细粒度单元测试。

// echoRoleHandler 把请求上下文中的角色写回响应体，便于断言鉴权结果。
func echoRoleHandler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(getRole(r)))
	}
}

func TestAuthMiddlewarePassthroughWithoutToken(t *testing.T) {
	mw := authMiddleware(echoRoleHandler(t))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "" {
		t.Errorf("role = %q, want empty", rec.Body.String())
	}
}

func TestAuthMiddlewareValidRoles(t *testing.T) {
	cases := []string{"student", "instructor", "admin"}
	for _, role := range cases {
		mw := authMiddleware(echoRoleHandler(t))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer role:"+role)
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("role %s status = %d, want 200", role, rec.Code)
		}
		if rec.Body.String() != role {
			t.Errorf("role = %q, want %q", rec.Body.String(), role)
		}
	}
}

func TestAuthMiddlewareCaseInsensitiveScheme(t *testing.T) {
	mw := authMiddleware(echoRoleHandler(t))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "bearer role:student")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "student" {
		t.Errorf("role = %q, want student", rec.Body.String())
	}
}

func TestAuthMiddlewareInvalidScheme(t *testing.T) {
	mw := authMiddleware(echoRoleHandler(t))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Basic role:student")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareMalformedHeader(t *testing.T) {
	mw := authMiddleware(echoRoleHandler(t))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareTokenMissingPrefix(t *testing.T) {
	mw := authMiddleware(echoRoleHandler(t))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer student")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareInvalidRoleValue(t *testing.T) {
	mw := authMiddleware(echoRoleHandler(t))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer role:superadmin")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireRoleMissingRole(t *testing.T) {
	h := requireRole(echoRoleHandler(t), "admin")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireRoleForbidden(t *testing.T) {
	h := requireRole(echoRoleHandler(t), "admin")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = withRole(req, "student")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestRequireRoleAllowed(t *testing.T) {
	h := requireRole(echoRoleHandler(t), "instructor", "admin")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = withRole(req, "admin")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestRateLimiterAllow(t *testing.T) {
	rl := newRateLimiter(3.0)
	for i := 0; i < 3; i++ {
		if !rl.allow("key") {
			t.Fatalf("allow #%d = false, want true", i+1)
		}
	}
	if rl.allow("key") {
		t.Fatal("allow #4 = true, want false")
	}
}

func TestRateLimiterIndependentKeys(t *testing.T) {
	rl := newRateLimiter(1.0)
	if !rl.allow("a") {
		t.Fatal("first allow for a should pass")
	}
	if rl.allow("a") {
		t.Fatal("second allow for a should fail")
	}
	if !rl.allow("b") {
		t.Fatal("first allow for b should pass (independent bucket)")
	}
}

func TestRateLimitKeyParsing(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1.2.3.4:8080", "1.2.3.4"},
		{"192.168.1.1:0", "192.168.1.1"},
		{"1.2.3.4", "1.2.3.4"},
		{"[::1]:8080", "[::1]"},
	}
	for _, c := range cases {
		if got := rateLimitKey(&http.Request{RemoteAddr: c.in}); got != c.want {
			t.Errorf("rateLimitKey(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRateLimitMiddlewareEnforcesLimit(t *testing.T) {
	srv := newTestServer()
	srv.rateLimiter = newRateLimiter(2.0)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mw := srv.rateLimitMiddleware(next)

	ok := 0
	limited := 0
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "9.9.9.9:1234"
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		if rec.Code == http.StatusOK {
			ok++
		} else if rec.Code == http.StatusTooManyRequests {
			limited++
		}
	}
	if ok != 2 {
		t.Errorf("allowed = %d, want 2", ok)
	}
	if limited != 3 {
		t.Errorf("limited = %d, want 3", limited)
	}
}

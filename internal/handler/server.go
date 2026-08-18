// Package handler 实现 HTTP 处理器层。
package handler

import (
	"errors"
	"net/http"
	"runtime/debug"
	"time"

	"onlineedu/internal/config"
	"onlineedu/internal/model"
	"onlineedu/internal/service"
	"onlineedu/internal/store"
	"onlineedu/pkg/httpx"
	"onlineedu/pkg/logger"
)

type Server struct {
	svc         *service.Service
	log         *logger.Logger
	cfg         *config.Config
	rateLimiter *rateLimiter
}

func NewServer(svc *service.Service, log *logger.Logger, cfg *config.Config) *Server {
	return &Server{svc: svc, log: log, cfg: cfg, rateLimiter: newRateLimiter(10.0)}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	s.registerInstructorRoutes(mux)
	s.registerStudentRoutes(mux)
	s.registerCourseRoutes(mux)
	s.registerChapterRoutes(mux)
	s.registerEnrollmentRoutes(mux)
	s.registerProgressRoutes(mux)
	s.registerReviewRoutes(mux)
	s.registerExportRoutes(mux)
	return s.loggingMiddleware(s.recoveryMiddleware(s.rateLimitMiddleware(authMiddleware(mux))))
}

func (s *Server) maxPageSize() int {
	if s.cfg != nil && s.cfg.MaxPageSize > 0 {
		return s.cfg.MaxPageSize
	}
	return 100
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Infof("%s %s %s %s", r.Method, r.URL.Path, r.RemoteAddr, time.Since(start))
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Errorf("panic: %v\n%s", rec, debug.Stack())
				httpx.InternalError(w, "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case model.IsValidationError(err):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, store.ErrNotFound):
		httpx.NotFound(w, err.Error())
	case errors.Is(err, store.ErrConflict):
		httpx.Conflict(w, err.Error())
	default:
		httpx.InternalError(w, err.Error())
	}
}

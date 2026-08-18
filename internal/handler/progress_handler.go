package handler

import (
	"net/http"

	"onlineedu/internal/model"
	"onlineedu/pkg/httpx"
)

func (s *Server) registerProgressRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/progress", requireRole(s.createProgress, "student", "admin"))
	mux.HandleFunc("GET /api/progress", s.listProgress)
	mux.HandleFunc("GET /api/progress/{id}", s.getProgress)
	mux.HandleFunc("PUT /api/progress/{id}", requireRole(s.updateProgress, "student", "admin"))
	mux.HandleFunc("DELETE /api/progress/{id}", requireRole(s.deleteProgress, "admin"))
}

type createProgressRequest struct {
	EnrollmentID   string `json:"enrollment_id"`
	ChapterID      string `json:"chapter_id"`
	Status         string `json:"status"`
	WatchedSeconds int    `json:"watched_seconds"`
}

func (s *Server) createProgress(w http.ResponseWriter, r *http.Request) {
	var req createProgressRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateProgress(model.Progress{EnrollmentID: req.EnrollmentID, ChapterID: req.ChapterID, Status: req.Status, WatchedSeconds: req.WatchedSeconds})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listProgress(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ProgressFilter{
		EnrollmentID: r.URL.Query().Get("enrollment_id"),
		ChapterID:    r.URL.Query().Get("chapter_id"),
		Status:       r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListProgress(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getProgress(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetProgress(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updateProgressRequest struct {
	Status         string `json:"status"`
	WatchedSeconds int    `json:"watched_seconds"`
}

func (s *Server) updateProgress(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateProgressRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateProgress(id, model.Progress{Status: req.Status, WatchedSeconds: req.WatchedSeconds})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteProgress(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteProgress(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

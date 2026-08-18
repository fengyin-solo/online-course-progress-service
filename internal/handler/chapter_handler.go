package handler

import (
	"net/http"

	"onlineedu/internal/model"
	"onlineedu/pkg/httpx"
)

func (s *Server) registerChapterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/chapters", requireRole(s.createChapter, "admin", "instructor"))
	mux.HandleFunc("GET /api/chapters", s.listChapters)
	mux.HandleFunc("GET /api/chapters/{id}", s.getChapter)
	mux.HandleFunc("PUT /api/chapters/{id}", requireRole(s.updateChapter, "admin", "instructor"))
	mux.HandleFunc("DELETE /api/chapters/{id}", requireRole(s.deleteChapter, "admin", "instructor"))
}

type createChapterRequest struct {
	CourseID        string `json:"course_id"`
	Title           string `json:"title"`
	Seq             int    `json:"seq"`
	DurationSeconds int    `json:"duration_seconds"`
	VideoURL        string `json:"video_url"`
}

func (s *Server) createChapter(w http.ResponseWriter, r *http.Request) {
	var req createChapterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateChapter(model.Chapter{CourseID: req.CourseID, Title: req.Title, Seq: req.Seq, DurationSeconds: req.DurationSeconds, VideoURL: req.VideoURL})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listChapters(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ChapterFilter{
		CourseID: r.URL.Query().Get("course_id"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListChapters(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getChapter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetChapter(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateChapterRequest struct {
	Title           string `json:"title"`
	Seq             int    `json:"seq"`
	DurationSeconds int    `json:"duration_seconds"`
	VideoURL        string `json:"video_url"`
}

func (s *Server) updateChapter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateChapterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateChapter(id, model.Chapter{Title: req.Title, Seq: req.Seq, DurationSeconds: req.DurationSeconds, VideoURL: req.VideoURL})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteChapter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteChapter(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

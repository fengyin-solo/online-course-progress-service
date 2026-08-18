package handler

import (
	"net/http"

	"onlineedu/internal/model"
	"onlineedu/pkg/httpx"
)

func (s *Server) registerReviewRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/reviews", requireRole(s.createReview, "student", "admin"))
	mux.HandleFunc("GET /api/reviews", s.listReviews)
	mux.HandleFunc("GET /api/reviews/{id}", s.getReview)
	mux.HandleFunc("PUT /api/reviews/{id}", requireRole(s.updateReview, "admin"))
	mux.HandleFunc("DELETE /api/reviews/{id}", requireRole(s.deleteReview, "admin"))
}

type createReviewRequest struct {
	StudentID string `json:"student_id"`
	CourseID  string `json:"course_id"`
	Rating    int    `json:"rating"`
	Comment   string `json:"comment"`
}

func (s *Server) createReview(w http.ResponseWriter, r *http.Request) {
	var req createReviewRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rev, err := s.svc.CreateReview(model.Review{StudentID: req.StudentID, CourseID: req.CourseID, Rating: req.Rating, Comment: req.Comment})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rev)
}

func (s *Server) listReviews(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ReviewFilter{
		StudentID: r.URL.Query().Get("student_id"),
		CourseID:  r.URL.Query().Get("course_id"),
	}
	items, total, err := s.svc.ListReviews(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rev, err := s.svc.GetReview(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rev)
}

type updateReviewRequest struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

func (s *Server) updateReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateReviewRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rev, err := s.svc.UpdateReview(id, model.Review{Rating: req.Rating, Comment: req.Comment})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rev)
}

func (s *Server) deleteReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteReview(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

package handler

import (
	"net/http"

	"onlineedu/internal/model"
	"onlineedu/pkg/httpx"
)

func (s *Server) registerEnrollmentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/enrollments", requireRole(s.createEnrollment, "student", "admin"))
	mux.HandleFunc("GET /api/enrollments", s.listEnrollments)
	mux.HandleFunc("GET /api/enrollments/{id}", s.getEnrollment)
	mux.HandleFunc("PUT /api/enrollments/{id}", requireRole(s.updateEnrollment, "admin"))
	mux.HandleFunc("DELETE /api/enrollments/{id}", requireRole(s.deleteEnrollment, "admin"))
}

type createEnrollmentRequest struct {
	StudentID string `json:"student_id"`
	CourseID  string `json:"course_id"`
}

func (s *Server) createEnrollment(w http.ResponseWriter, r *http.Request) {
	var req createEnrollmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateEnrollment(model.Enrollment{StudentID: req.StudentID, CourseID: req.CourseID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listEnrollments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EnrollmentFilter{
		StudentID: r.URL.Query().Get("student_id"),
		CourseID:  r.URL.Query().Get("course_id"),
		Status:    r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListEnrollments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEnrollment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	e, err := s.svc.GetEnrollment(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateEnrollmentRequest struct {
	Status string `json:"status"`
}

func (s *Server) updateEnrollment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateEnrollmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateEnrollment(id, model.Enrollment{Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteEnrollment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteEnrollment(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

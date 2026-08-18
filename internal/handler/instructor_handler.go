package handler

import (
	"net/http"

	"onlineedu/internal/model"
	"onlineedu/pkg/httpx"
)

func (s *Server) registerInstructorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/instructors", requireRole(s.createInstructor, "admin"))
	mux.HandleFunc("GET /api/instructors", s.listInstructors)
	mux.HandleFunc("GET /api/instructors/{id}", s.getInstructor)
	mux.HandleFunc("PUT /api/instructors/{id}", requireRole(s.updateInstructor, "admin", "instructor"))
	mux.HandleFunc("DELETE /api/instructors/{id}", requireRole(s.deleteInstructor, "admin"))
}

type createInstructorRequest struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	Bio   string `json:"bio"`
}

func (s *Server) createInstructor(w http.ResponseWriter, r *http.Request) {
	var req createInstructorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	i, err := s.svc.CreateInstructor(model.Instructor{Name: req.Name, Title: req.Title, Bio: req.Bio})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, i)
}

func (s *Server) listInstructors(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.InstructorFilter{Keyword: r.URL.Query().Get("keyword")}
	items, total, err := s.svc.ListInstructors(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getInstructor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i, err := s.svc.GetInstructor(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, i)
}

type updateInstructorRequest struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	Bio   string `json:"bio"`
}

func (s *Server) updateInstructor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateInstructorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	i, err := s.svc.UpdateInstructor(id, model.Instructor{Name: req.Name, Title: req.Title, Bio: req.Bio})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, i)
}

func (s *Server) deleteInstructor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteInstructor(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

package handler

import (
	"net/http"

	"onlineedu/internal/model"
	"onlineedu/pkg/httpx"
)

func (s *Server) registerStudentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/students", s.createStudent)
	mux.HandleFunc("GET /api/students", s.listStudents)
	mux.HandleFunc("GET /api/students/{id}", s.getStudent)
	mux.HandleFunc("PUT /api/students/{id}", requireRole(s.updateStudent, "admin", "student"))
	mux.HandleFunc("DELETE /api/students/{id}", requireRole(s.deleteStudent, "admin"))
}

type createStudentRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (s *Server) createStudent(w http.ResponseWriter, r *http.Request) {
	var req createStudentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	st, err := s.svc.CreateStudent(model.Student{Name: req.Name, Email: req.Email})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, st)
}

func (s *Server) listStudents(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.StudentFilter{Keyword: r.URL.Query().Get("keyword")}
	items, total, err := s.svc.ListStudents(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	st, err := s.svc.GetStudent(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

type updateStudentRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (s *Server) updateStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateStudentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	st, err := s.svc.UpdateStudent(id, model.Student{Name: req.Name, Email: req.Email})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

func (s *Server) deleteStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteStudent(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

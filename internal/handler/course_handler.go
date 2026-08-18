package handler

import (
	"net/http"
	"strconv"

	"onlineedu/internal/model"
	"onlineedu/pkg/httpx"
)

func (s *Server) registerCourseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/courses", requireRole(s.createCourse, "admin", "instructor"))
	mux.HandleFunc("GET /api/courses", s.listCourses)
	mux.HandleFunc("GET /api/courses/{id}", s.getCourse)
	mux.HandleFunc("PUT /api/courses/{id}", requireRole(s.updateCourse, "admin", "instructor"))
	mux.HandleFunc("DELETE /api/courses/{id}", requireRole(s.deleteCourse, "admin", "instructor"))
}

type createCourseRequest struct {
	InstructorID string `json:"instructor_id"`
	Title        string `json:"title"`
	Category     string `json:"category"`
	Price        int64  `json:"price"`
}

func (s *Server) createCourse(w http.ResponseWriter, r *http.Request) {
	var req createCourseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCourse(model.Course{InstructorID: req.InstructorID, Title: req.Title, Category: req.Category, Price: req.Price})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCourses(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	minPrice, _ := strconv.ParseInt(r.URL.Query().Get("min_price"), 10, 64)
	maxPrice, _ := strconv.ParseInt(r.URL.Query().Get("max_price"), 10, 64)
	filter := model.CourseFilter{
		Category:     r.URL.Query().Get("category"),
		Status:       r.URL.Query().Get("status"),
		InstructorID: r.URL.Query().Get("instructor_id"),
		Keyword:      r.URL.Query().Get("keyword"),
		MinPrice:     minPrice,
		MaxPrice:     maxPrice,
	}
	items, total, err := s.svc.ListCourses(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCourse(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCourse(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCourseRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Price    int64  `json:"price"`
	Status   string `json:"status"`
}

func (s *Server) updateCourse(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCourseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCourse(id, model.Course{Title: req.Title, Category: req.Category, Price: req.Price, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCourse(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCourse(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

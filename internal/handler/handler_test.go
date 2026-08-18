package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"onlineedu/internal/config"
	"onlineedu/internal/model"
	"onlineedu/internal/service"
	"onlineedu/internal/store"
	"onlineedu/pkg/httpx"
	"onlineedu/pkg/logger"
)

func newTestServer() *Server {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	return NewServer(svc, log, cfg)
}

func TestCreateInstructorHandler(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"Alice","title":"高级讲师","bio":"简介"}`
	req := httptest.NewRequest(http.MethodPost, "/api/instructors", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var resp httpx.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	data, _ := json.Marshal(resp.Data)
	var ins model.Instructor
	_ = json.Unmarshal(data, &ins)
	if ins.Name != "Alice" {
		t.Errorf("name = %s", ins.Name)
	}
}

func TestCreateInstructorUnauthorized(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"Alice","title":"T","bio":"B"}`
	req := httptest.NewRequest(http.MethodPost, "/api/instructors", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestCreateInstructorForbidden(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"Alice","title":"T","bio":"B"}`
	req := httptest.NewRequest(http.MethodPost, "/api/instructors", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestListInstructorsHandler(t *testing.T) {
	srv := newTestServer()
	_, _ = srv.svc.CreateInstructor(model.Instructor{Name: "Alice", Title: "T"})
	req := httptest.NewRequest(http.MethodGet, "/api/instructors", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetInstructorHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "Alice", Title: "T"})
	req := httptest.NewRequest(http.MethodGet, "/api/instructors/"+ins.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetInstructorNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/instructors/x", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestUpdateInstructorHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "Alice", Title: "T"})
	body := `{"name":"Bob","title":"T2","bio":"B2"}`
	req := httptest.NewRequest(http.MethodPut, "/api/instructors/"+ins.ID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteInstructorHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "Alice", Title: "T"})
	req := httptest.NewRequest(http.MethodDelete, "/api/instructors/"+ins.ID, nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestCreateStudentHandler(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"Tom","email":"tom@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/students", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}

func TestCreateStudentBadRequest(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"","email":"tom@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/students", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestListStudentsHandler(t *testing.T) {
	srv := newTestServer()
	_, _ = srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	req := httptest.NewRequest(http.MethodGet, "/api/students?keyword=tom", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetStudentHandler(t *testing.T) {
	srv := newTestServer()
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	req := httptest.NewRequest(http.MethodGet, "/api/students/"+st.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUpdateStudentHandler(t *testing.T) {
	srv := newTestServer()
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	body := `{"name":"Tom2","email":"tom2@example.com"}`
	req := httptest.NewRequest(http.MethodPut, "/api/students/"+st.ID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteStudentHandler(t *testing.T) {
	srv := newTestServer()
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	req := httptest.NewRequest(http.MethodDelete, "/api/students/"+st.ID, nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestCreateCourseHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	body := `{"instructor_id":"` + ins.ID + `","title":"Go","category":"编程","price":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/courses", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}

func TestCreateCourseValidation(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	body := `{"instructor_id":"` + ins.ID + `","title":"","category":"编程","price":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/courses", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestListCoursesHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	_, _ = srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	req := httptest.NewRequest(http.MethodGet, "/api/courses?category=编程", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetCourseHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	req := httptest.NewRequest(http.MethodGet, "/api/courses/"+c.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUpdateCourseHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	body := `{"title":"Go2","category":"编程","price":200,"status":"published"}`
	req := httptest.NewRequest(http.MethodPut, "/api/courses/"+c.ID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteCourseHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	req := httptest.NewRequest(http.MethodDelete, "/api/courses/"+c.ID, nil)
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestCreateChapterHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	body := `{"course_id":"` + c.ID + `","title":"Ch1","seq":1,"duration_seconds":60}`
	req := httptest.NewRequest(http.MethodPost, "/api/chapters", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}

func TestListChaptersHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	_, _ = srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	req := httptest.NewRequest(http.MethodGet, "/api/chapters?course_id="+c.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetChapterHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	req := httptest.NewRequest(http.MethodGet, "/api/chapters/"+ch.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUpdateChapterHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	body := `{"title":"Ch2","seq":2,"duration_seconds":120}`
	req := httptest.NewRequest(http.MethodPut, "/api/chapters/"+ch.ID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteChapterHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	req := httptest.NewRequest(http.MethodDelete, "/api/chapters/"+ch.ID, nil)
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestCreateEnrollmentHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	body := `{"student_id":"` + st.ID + `","course_id":"` + c.ID + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/enrollments", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}

func TestCreateEnrollmentConflict(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	body := `{"student_id":"` + st.ID + `","course_id":"` + c.ID + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/enrollments", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	req2 := httptest.NewRequest(http.MethodPost, "/api/enrollments", strings.NewReader(body))
	req2.Header.Set("Authorization", "Bearer role:student")
	rec2 := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rec2.Code)
	}
}

func TestListEnrollmentsHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	req := httptest.NewRequest(http.MethodGet, "/api/enrollments?student_id="+st.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetEnrollmentHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	req := httptest.NewRequest(http.MethodGet, "/api/enrollments/"+e.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUpdateEnrollmentHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	body := `{"status":"completed"}`
	req := httptest.NewRequest(http.MethodPut, "/api/enrollments/"+e.ID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteEnrollmentHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	req := httptest.NewRequest(http.MethodDelete, "/api/enrollments/"+e.ID, nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestCreateProgressHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	body := `{"enrollment_id":"` + e.ID + `","chapter_id":"` + ch.ID + `","watched_seconds":10}`
	req := httptest.NewRequest(http.MethodPost, "/api/progress", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}

func TestListProgressHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	_, _ = srv.svc.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID})
	req := httptest.NewRequest(http.MethodGet, "/api/progress?enrollment_id="+e.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetProgressHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	p, _ := srv.svc.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID})
	req := httptest.NewRequest(http.MethodGet, "/api/progress/"+p.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUpdateProgressHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	p, _ := srv.svc.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID})
	body := `{"status":"completed","watched_seconds":60}`
	req := httptest.NewRequest(http.MethodPut, "/api/progress/"+p.ID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteProgressHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := srv.svc.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	p, _ := srv.svc.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID})
	req := httptest.NewRequest(http.MethodDelete, "/api/progress/"+p.ID, nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestCreateReviewHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	body := `{"student_id":"` + st.ID + `","course_id":"` + c.ID + `","rating":5,"comment":"很好"}`
	req := httptest.NewRequest(http.MethodPost, "/api/reviews", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}

func TestCreateReviewBadRating(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	body := `{"student_id":"` + st.ID + `","course_id":"` + c.ID + `","rating":0}`
	req := httptest.NewRequest(http.MethodPost, "/api/reviews", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestListReviewsHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	_, _ = srv.svc.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5})
	req := httptest.NewRequest(http.MethodGet, "/api/reviews?course_id="+c.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetReviewHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	r, _ := srv.svc.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5})
	req := httptest.NewRequest(http.MethodGet, "/api/reviews/"+r.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUpdateReviewHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	r, _ := srv.svc.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5})
	body := `{"rating":3,"comment":"一般"}`
	req := httptest.NewRequest(http.MethodPut, "/api/reviews/"+r.ID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDeleteReviewHandler(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	r, _ := srv.svc.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5})
	req := httptest.NewRequest(http.MethodDelete, "/api/reviews/"+r.ID, nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestExportSummaryHandler(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/export/summary", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestExportSummaryForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/export/summary", nil)
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestAuthMiddlewareInvalidToken(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"Alice","title":"T","bio":"B"}`
	req := httptest.NewRequest(http.MethodPost, "/api/instructors", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer invalid")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	srv := newTestServer()
	for i := 0; i < 15; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/students", nil)
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/students", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", rec.Code)
	}
}

func TestBadRequestBody(t *testing.T) {
	srv := newTestServer()
	body := `{"name":"Alice","title":"T","bio":"B"}{"x":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/instructors", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestPaginationParams(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	for i := 0; i < 5; i++ {
		_, _ = srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "C" + string(rune('0'+i)), Category: "编程", Price: 100})
	}
	req := httptest.NewRequest(http.MethodGet, "/api/courses?page=1&size=2", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp httpx.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	_ = json.Unmarshal(data, &result)
	if result.Pagination.Total != 5 {
		t.Errorf("total = %d, want 5", result.Pagination.Total)
	}
}

func TestPaginationOverflow(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/students?page=999&size=10", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp httpx.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	_ = json.Unmarshal(data, &result)
	if len(result.Items.([]interface{})) != 0 {
		t.Errorf("items = %d, want 0", len(result.Items.([]interface{})))
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/students", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code == http.StatusInternalServerError {
		t.Errorf("unexpected 500")
	}
}

func TestWriteServiceErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"validation", model.NewValidationError("x", "y"), http.StatusBadRequest},
		{"not found", store.ErrNotFound, http.StatusNotFound},
		{"conflict", store.ErrConflict, http.StatusConflict},
		{"other", bytes.ErrTooLarge, http.StatusInternalServerError},
	}
	for _, tc := range tests {
		rec := httptest.NewRecorder()
		writeServiceError(rec, tc.err)
		if rec.Code != tc.wantStatus {
			t.Errorf("%s: status = %d, want %d", tc.name, rec.Code, tc.wantStatus)
		}
	}
}

func TestCreateCourseForbidden(t *testing.T) {
	srv := newTestServer()
	body := `{"instructor_id":"x","title":"Go","category":"编程","price":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/courses", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestCreateEnrollmentForbidden(t *testing.T) {
	srv := newTestServer()
	body := `{"student_id":"x","course_id":"y"}`
	req := httptest.NewRequest(http.MethodPost, "/api/enrollments", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestCreateProgressForbidden(t *testing.T) {
	srv := newTestServer()
	body := `{"enrollment_id":"x","chapter_id":"y"}`
	req := httptest.NewRequest(http.MethodPost, "/api/progress", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestCreateReviewForbidden(t *testing.T) {
	srv := newTestServer()
	body := `{"student_id":"x","course_id":"y","rating":5}`
	req := httptest.NewRequest(http.MethodPost, "/api/reviews", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestUpdateEnrollmentForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/enrollments/x", strings.NewReader(`{"status":"completed"}`))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestDeleteInstructorForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/instructors/x", nil)
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestDeleteCourseForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/courses/x", nil)
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestDeleteChapterForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/chapters/x", nil)
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestDeleteEnrollmentForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/enrollments/x", nil)
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestDeleteProgressForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/progress/x", nil)
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestDeleteReviewForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/reviews/x", nil)
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestUpdateInstructorForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/instructors/x", strings.NewReader(`{"name":"A","title":"T"}`))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestUpdateCourseForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/courses/x", strings.NewReader(`{"title":"Go"}`))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestUpdateChapterForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/chapters/x", strings.NewReader(`{"title":"Ch"}`))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestUpdateProgressForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/progress/x", strings.NewReader(`{"status":"completed"}`))
	req.Header.Set("Authorization", "Bearer role:instructor")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestUpdateReviewForbidden(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/reviews/x", strings.NewReader(`{"rating":3}`))
	req.Header.Set("Authorization", "Bearer role:student")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestExportSummaryUnauthorized(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/export/summary", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestCreateInstructorInvalidBody(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/instructors", strings.NewReader(`{`))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestUpdateStudentNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/students/x", strings.NewReader(`{"name":"A","email":"a@b.com"}`))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestUpdateCourseNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/courses/x", strings.NewReader(`{"title":"Go"}`))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestUpdateChapterNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/chapters/x", strings.NewReader(`{"title":"Ch"}`))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestUpdateEnrollmentNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/enrollments/x", strings.NewReader(`{"status":"completed"}`))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestUpdateProgressNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/progress/x", strings.NewReader(`{"status":"completed"}`))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestUpdateReviewNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPut, "/api/reviews/x", strings.NewReader(`{"rating":3}`))
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteStudentNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/students/x", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteCourseNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/courses/x", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteChapterNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/chapters/x", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteEnrollmentNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/enrollments/x", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteProgressNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/progress/x", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteReviewNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/reviews/x", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteInstructorNotFound(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/instructors/x", nil)
	req.Header.Set("Authorization", "Bearer role:admin")
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestListCoursesWithInstructorFilter(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	_, _ = srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	req := httptest.NewRequest(http.MethodGet, "/api/courses?instructor_id="+ins.ID, nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp httpx.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	_ = json.Unmarshal(data, &result)
	if result.Pagination.Total != 1 {
		t.Errorf("total = %d, want 1", result.Pagination.Total)
	}
}

func TestListCoursesWithKeywordFilter(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	_, _ = srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go基础", Category: "编程", Price: 100})
	_, _ = srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Python基础", Category: "编程", Price: 100})
	req := httptest.NewRequest(http.MethodGet, "/api/courses?keyword=Go", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp httpx.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	_ = json.Unmarshal(data, &result)
	if result.Pagination.Total != 1 {
		t.Errorf("total = %d, want 1", result.Pagination.Total)
	}
}

func TestListCoursesWithMinMaxPrice(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	_, _ = srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Cheap", Category: "编程", Price: 50})
	_, _ = srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Expensive", Category: "编程", Price: 500})
	req := httptest.NewRequest(http.MethodGet, "/api/courses?min_price=100&max_price=200", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp httpx.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	_ = json.Unmarshal(data, &result)
	if result.Pagination.Total != 0 {
		t.Errorf("total = %d, want 0", result.Pagination.Total)
	}
}

func TestListEnrollmentsWithStatusFilter(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	req := httptest.NewRequest(http.MethodGet, "/api/enrollments?status=active", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp httpx.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	_ = json.Unmarshal(data, &result)
	if result.Pagination.Total != 1 {
		t.Errorf("total = %d, want 1", result.Pagination.Total)
	}
}

func TestListReviewsWithRatingFilter(t *testing.T) {
	srv := newTestServer()
	ins, _ := srv.svc.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := srv.svc.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := srv.svc.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = srv.svc.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = srv.svc.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	_, _ = srv.svc.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5})
	req := httptest.NewRequest(http.MethodGet, "/api/reviews?min_rating=4&max_rating=5", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp httpx.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	_ = json.Unmarshal(data, &result)
	if result.Pagination.Total != 1 {
		t.Errorf("total = %d, want 1", result.Pagination.Total)
	}
}

func TestServerMaxPageSize(t *testing.T) {
	srv := newTestServer()
	if srv.maxPageSize() != 100 {
		t.Errorf("maxPageSize = %d, want 100", srv.maxPageSize())
	}
}

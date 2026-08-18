package store

import (
	"testing"
	"time"

	"onlineedu/internal/model"
)

func TestInstructorStore(t *testing.T) {
	s := NewMemoryStore()
	i := &model.Instructor{ID: "i1", Name: "Alice", Title: "高级讲师", CreatedAt: time.Now()}
	if err := s.CreateInstructor(i); err != nil {
		t.Fatalf("create instructor: %v", err)
	}
	got, err := s.GetInstructor("i1")
	if err != nil {
		t.Fatalf("get instructor: %v", err)
	}
	if got.Name != "Alice" {
		t.Errorf("name = %s, want Alice", got.Name)
	}
	if _, err := s.GetInstructor("x"); err != ErrNotFound {
		t.Errorf("get missing instructor = %v, want ErrNotFound", err)
	}
	i.Name = "Bob"
	if err := s.UpdateInstructor(i); err != nil {
		t.Fatalf("update instructor: %v", err)
	}
	if err := s.DeleteInstructor("i1"); err != nil {
		t.Fatalf("delete instructor: %v", err)
	}
	if _, err := s.GetInstructor("i1"); err != ErrNotFound {
		t.Errorf("after delete get = %v, want ErrNotFound", err)
	}
	if err := s.UpdateInstructor(i); err != ErrNotFound {
		t.Errorf("update missing = %v, want ErrNotFound", err)
	}
	if err := s.DeleteInstructor("i1"); err != ErrNotFound {
		t.Errorf("delete missing = %v, want ErrNotFound", err)
	}
}

func TestStudentStore(t *testing.T) {
	s := NewMemoryStore()
	st := &model.Student{ID: "s1", Name: "Tom", Email: "tom@example.com", CreatedAt: time.Now()}
	if err := s.CreateStudent(st); err != nil {
		t.Fatalf("create student: %v", err)
	}
	if err := s.CreateStudent(&model.Student{ID: "s2", Name: "Jerry", Email: "tom@example.com", CreatedAt: time.Now()}); err != ErrConflict {
		t.Errorf("duplicate email = %v, want ErrConflict", err)
	}
	got, err := s.GetStudent("s1")
	if err != nil {
		t.Fatalf("get student: %v", err)
	}
	if got.Email != "tom@example.com" {
		t.Errorf("email = %s", got.Email)
	}
	st.Name = "Tom2"
	if err := s.UpdateStudent(st); err != nil {
		t.Fatalf("update student: %v", err)
	}
	if err := s.DeleteStudent("s1"); err != nil {
		t.Fatalf("delete student: %v", err)
	}
	if _, err := s.GetStudent("s1"); err != ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

func TestCourseStore(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Course{ID: "c1", InstructorID: "i1", Title: "Go", Category: "编程", Price: 1000, Status: model.CourseStatusDraft, CreatedAt: time.Now()}
	if err := s.CreateCourse(c); err != nil {
		t.Fatalf("create course: %v", err)
	}
	got, err := s.GetCourse("c1")
	if err != nil {
		t.Fatalf("get course: %v", err)
	}
	if got.Title != "Go" {
		t.Errorf("title = %s", got.Title)
	}
	c.Title = "Go2"
	if err := s.UpdateCourse(c); err != nil {
		t.Fatalf("update course: %v", err)
	}
	if err := s.DeleteCourse("c1"); err != nil {
		t.Fatalf("delete course: %v", err)
	}
	if _, err := s.GetCourse("c1"); err != ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

func TestChapterStore(t *testing.T) {
	s := NewMemoryStore()
	ch := &model.Chapter{ID: "ch1", CourseID: "c1", Title: "第1章", Seq: 1, DurationSeconds: 120, CreatedAt: time.Now()}
	if err := s.CreateChapter(ch); err != nil {
		t.Fatalf("create chapter: %v", err)
	}
	got, err := s.GetChapter("ch1")
	if err != nil {
		t.Fatalf("get chapter: %v", err)
	}
	if got.Title != "第1章" {
		t.Errorf("title = %s", got.Title)
	}
	list := s.ListChaptersByCourse("c1")
	if len(list) != 1 {
		t.Errorf("chapters by course = %d, want 1", len(list))
	}
	ch.Title = "第1章更新"
	if err := s.UpdateChapter(ch); err != nil {
		t.Fatalf("update chapter: %v", err)
	}
	if err := s.DeleteChapter("ch1"); err != nil {
		t.Fatalf("delete chapter: %v", err)
	}
	if _, err := s.GetChapter("ch1"); err != ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

func TestEnrollmentStore(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Enrollment{ID: "e1", StudentID: "s1", CourseID: "c1", Status: model.EnrollmentStatusActive, CreatedAt: time.Now()}
	if err := s.CreateEnrollment(e); err != nil {
		t.Fatalf("create enrollment: %v", err)
	}
	if err := s.CreateEnrollment(&model.Enrollment{ID: "e2", StudentID: "s1", CourseID: "c1", CreatedAt: time.Now()}); err != ErrConflict {
		t.Errorf("duplicate enrollment = %v, want ErrConflict", err)
	}
	got, err := s.GetEnrollment("e1")
	if err != nil {
		t.Fatalf("get enrollment: %v", err)
	}
	if got.StudentID != "s1" {
		t.Errorf("student_id = %s", got.StudentID)
	}
	ge, err := s.GetEnrollmentByStudentCourse("s1", "c1")
	if err != nil {
		t.Fatalf("get by student course: %v", err)
	}
	if ge.ID != "e1" {
		t.Errorf("id = %s", ge.ID)
	}
	list := s.ListEnrollmentsByCourse("c1")
	if len(list) != 1 {
		t.Errorf("enrollments by course = %d, want 1", len(list))
	}
	e.Status = model.EnrollmentStatusCompleted
	if err := s.UpdateEnrollment(e); err != nil {
		t.Fatalf("update enrollment: %v", err)
	}
	if err := s.DeleteEnrollment("e1"); err != nil {
		t.Fatalf("delete enrollment: %v", err)
	}
	if _, err := s.GetEnrollment("e1"); err != ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

func TestProgressStore(t *testing.T) {
	s := NewMemoryStore()
	p := &model.Progress{ID: "p1", EnrollmentID: "e1", ChapterID: "ch1", Status: model.ProgressStatusNotStarted, WatchedSeconds: 0, UpdatedAt: time.Now()}
	if err := s.CreateProgress(p); err != nil {
		t.Fatalf("create progress: %v", err)
	}
	if err := s.CreateProgress(&model.Progress{ID: "p2", EnrollmentID: "e1", ChapterID: "ch1", UpdatedAt: time.Now()}); err != ErrConflict {
		t.Errorf("duplicate progress = %v, want ErrConflict", err)
	}
	got, err := s.GetProgress("p1")
	if err != nil {
		t.Fatalf("get progress: %v", err)
	}
	if got.EnrollmentID != "e1" {
		t.Errorf("enrollment_id = %s", got.EnrollmentID)
	}
	gp, err := s.GetProgressByEnrollmentChapter("e1", "ch1")
	if err != nil {
		t.Fatalf("get by enrollment chapter: %v", err)
	}
	if gp.ID != "p1" {
		t.Errorf("id = %s", gp.ID)
	}
	list := s.ListProgressByEnrollment("e1")
	if len(list) != 1 {
		t.Errorf("progress by enrollment = %d, want 1", len(list))
	}
	p.Status = model.ProgressStatusCompleted
	if err := s.UpdateProgress(p); err != nil {
		t.Fatalf("update progress: %v", err)
	}
	if err := s.DeleteProgress("p1"); err != nil {
		t.Fatalf("delete progress: %v", err)
	}
	if _, err := s.GetProgress("p1"); err != ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

func TestReviewStore(t *testing.T) {
	s := NewMemoryStore()
	r := &model.Review{ID: "r1", StudentID: "s1", CourseID: "c1", Rating: 5, Comment: "很好", CreatedAt: time.Now()}
	if err := s.CreateReview(r); err != nil {
		t.Fatalf("create review: %v", err)
	}
	if err := s.CreateReview(&model.Review{ID: "r2", StudentID: "s1", CourseID: "c1", Rating: 4, CreatedAt: time.Now()}); err != ErrConflict {
		t.Errorf("duplicate review = %v, want ErrConflict", err)
	}
	got, err := s.GetReview("r1")
	if err != nil {
		t.Fatalf("get review: %v", err)
	}
	if got.Rating != 5 {
		t.Errorf("rating = %d", got.Rating)
	}
	gr, err := s.GetReviewByStudentCourse("s1", "c1")
	if err != nil {
		t.Fatalf("get by student course: %v", err)
	}
	if gr.ID != "r1" {
		t.Errorf("id = %s", gr.ID)
	}
	list := s.ListReviewsByCourse("c1")
	if len(list) != 1 {
		t.Errorf("reviews by course = %d, want 1", len(list))
	}
	r.Rating = 4
	if err := s.UpdateReview(r); err != nil {
		t.Fatalf("update review: %v", err)
	}
	if err := s.DeleteReview("r1"); err != nil {
		t.Fatalf("delete review: %v", err)
	}
	if _, err := s.GetReview("r1"); err != ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

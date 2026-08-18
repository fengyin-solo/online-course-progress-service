package service

import (
	"testing"

	"onlineedu/internal/config"
	"onlineedu/internal/model"
	"onlineedu/internal/store"
	"onlineedu/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestCreateInstructor(t *testing.T) {
	s := newTestService()
	i, err := s.CreateInstructor(model.Instructor{Name: "Alice", Title: "讲师"})
	if err != nil {
		t.Fatalf("create instructor: %v", err)
	}
	if i.Name != "Alice" {
		t.Errorf("name = %s", i.Name)
	}
	if _, err := s.CreateInstructor(model.Instructor{Name: ""}); err == nil {
		t.Error("expected validation error for empty name")
	}
}

func TestListInstructorsPagination(t *testing.T) {
	s := newTestService()
	for j := 0; j < 5; j++ {
		_, _ = s.CreateInstructor(model.Instructor{Name: "Ins" + string(rune('A'+j)), Title: "T"})
	}
	items, total, err := s.ListInstructors(model.InstructorFilter{}, 1, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(items) != 2 {
		t.Errorf("len = %d, want 2", len(items))
	}
	items, total, err = s.ListInstructors(model.InstructorFilter{}, 10, 2)
	if err != nil {
		t.Fatalf("list page 10: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}

func TestCreateStudent(t *testing.T) {
	s := newTestService()
	st, err := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	if st.Email != "tom@example.com" {
		t.Errorf("email = %s", st.Email)
	}
	if _, err := s.CreateStudent(model.Student{Name: "Tom2", Email: "tom@example.com"}); err != store.ErrConflict {
		t.Errorf("duplicate email = %v, want ErrConflict", err)
	}
	if _, err := s.CreateStudent(model.Student{Name: "", Email: "a@b.com"}); err == nil {
		t.Error("expected validation error for empty name")
	}
	if _, err := s.CreateStudent(model.Student{Name: "X", Email: "bad"}); err == nil {
		t.Error("expected validation error for bad email")
	}
}

func TestCreateCourse(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateCourse(model.Course{InstructorID: "x", Title: "Go", Category: "编程", Price: 100}); err == nil {
		t.Error("expected validation error for missing instructor")
	}
	ins, _ := s.CreateInstructor(model.Instructor{Name: "Alice", Title: "讲师"})
	c, err := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	if err != nil {
		t.Fatalf("create course: %v", err)
	}
	if c.Status != model.CourseStatusDraft {
		t.Errorf("status = %s, want draft", c.Status)
	}
	if _, err := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "", Category: "编程", Price: 100}); err == nil {
		t.Error("expected validation error for empty title")
	}
	if _, err := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: -1}); err == nil {
		t.Error("expected validation error for negative price")
	}
	if _, err := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go2", Category: "编程", Price: 0}); err != nil {
		t.Fatalf("create course price=0: %v", err)
	}
}

func TestCourseStatusTransition(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})

	cases := []struct {
		from string
		to   string
		ok   bool
	}{
		{model.CourseStatusDraft, model.CourseStatusPublished, true},
		{model.CourseStatusDraft, model.CourseStatusArchived, false},
		{model.CourseStatusDraft, model.CourseStatusDraft, true},
		{model.CourseStatusPublished, model.CourseStatusArchived, true},
		{model.CourseStatusPublished, model.CourseStatusDraft, false},
		{model.CourseStatusArchived, model.CourseStatusDraft, false},
	}

	for _, tc := range cases {
		c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100, Status: tc.from})
		_, err := s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: tc.to})
		if tc.ok && err != nil {
			t.Errorf("transition %s->%s: expected ok, got %v", tc.from, tc.to, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("transition %s->%s: expected error, got nil", tc.from, tc.to)
		}
	}
}

func TestDeleteCourseWithActiveEnrollment(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	if err := s.DeleteCourse(c.ID); err == nil {
		t.Error("expected error deleting course with active enrollment")
	}
}

func TestCreateEnrollment(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})

	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: "x", CourseID: c.ID}); err == nil {
		t.Error("expected error for missing student")
	}
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: "x"}); err == nil {
		t.Error("expected error for missing course")
	}
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID}); err == nil {
		t.Error("expected error for unpublished course")
	}

	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, err := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	if err != nil {
		t.Fatalf("create enrollment: %v", err)
	}
	if e.Status != model.EnrollmentStatusActive {
		t.Errorf("status = %s, want active", e.Status)
	}
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID}); err != store.ErrConflict {
		t.Errorf("duplicate enrollment = %v, want ErrConflict", err)
	}
}

func TestEnrollmentStatusTransition(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})

	cases := []struct {
		from string
		to   string
		ok   bool
	}{
		{model.EnrollmentStatusActive, model.EnrollmentStatusCompleted, true},
		{model.EnrollmentStatusActive, model.EnrollmentStatusCancelled, true},
		{model.EnrollmentStatusActive, model.EnrollmentStatusActive, true},
		{model.EnrollmentStatusCompleted, model.EnrollmentStatusCancelled, false},
		{model.EnrollmentStatusCancelled, model.EnrollmentStatusActive, false},
	}

	for i, tc := range cases {
		st, _ := s.CreateStudent(model.Student{Name: "S" + string(rune('0'+i)), Email: "s" + string(rune('0'+i)) + "@example.com"})
		e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
		if tc.from != e.Status {
			_, _ = s.UpdateEnrollment(e.ID, model.Enrollment{Status: tc.from})
		}
		_, err := s.UpdateEnrollment(e.ID, model.Enrollment{Status: tc.to})
		if tc.ok && err != nil {
			t.Errorf("enrollment %s->%s: expected ok, got %v", tc.from, tc.to, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("enrollment %s->%s: expected error, got nil", tc.from, tc.to)
		}
	}
}

func TestCreateChapter(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateChapter(model.Chapter{CourseID: "x", Title: "Ch1", Seq: 1}); err == nil {
		t.Error("expected error for missing course")
	}
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	ch, err := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	if err != nil {
		t.Fatalf("create chapter: %v", err)
	}
	if ch.DurationSeconds != 60 {
		t.Errorf("duration = %d", ch.DurationSeconds)
	}
	if _, err := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "", Seq: 1}); err == nil {
		t.Error("expected validation error for empty title")
	}
	if _, err := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch", Seq: 0}); err == nil {
		t.Error("expected validation error for seq=0")
	}
	if _, err := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch", Seq: 1, DurationSeconds: -1}); err == nil {
		t.Error("expected validation error for negative duration")
	}
}

func TestCreateProgress(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})

	if _, err := s.CreateProgress(model.Progress{EnrollmentID: "x", ChapterID: ch.ID}); err == nil {
		t.Error("expected error for missing enrollment")
	}
	if _, err := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: "x"}); err == nil {
		t.Error("expected error for missing chapter")
	}
	p, err := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID, WatchedSeconds: 10})
	if err != nil {
		t.Fatalf("create progress: %v", err)
	}
	if p.WatchedSeconds != 10 {
		t.Errorf("watched = %d", p.WatchedSeconds)
	}
	if _, err := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID}); err != store.ErrConflict {
		t.Errorf("duplicate progress = %v, want ErrConflict", err)
	}
}

func TestAutoCompleteEnrollment(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch1, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	ch2, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch2", Seq: 2, DurationSeconds: 60})

	p1, _ := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch1.ID})
	p2, _ := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch2.ID})

	_, _ = s.UpdateProgress(p1.ID, model.Progress{Status: model.ProgressStatusCompleted, WatchedSeconds: 60})
	e2, _ := s.store.GetEnrollment(e.ID)
	if e2.Status != model.EnrollmentStatusActive {
		t.Errorf("after 1 progress status = %s, want active", e2.Status)
	}
	_, _ = s.UpdateProgress(p2.ID, model.Progress{Status: model.ProgressStatusCompleted, WatchedSeconds: 60})
	e3, _ := s.store.GetEnrollment(e.ID)
	if e3.Status != model.EnrollmentStatusCompleted {
		t.Errorf("after all completed status = %s, want completed", e3.Status)
	}
}

func TestCreateReview(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	st2, _ := s.CreateStudent(model.Student{Name: "Jerry", Email: "jerry@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	e2, _ := s.CreateEnrollment(model.Enrollment{StudentID: st2.ID, CourseID: c.ID})
	e2, _ = s.UpdateEnrollment(e2.ID, model.Enrollment{Status: model.EnrollmentStatusCancelled})

	if _, err := s.CreateReview(model.Review{StudentID: "x", CourseID: c.ID, Rating: 5}); err == nil {
		t.Error("expected error for missing student")
	}
	if _, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: "x", Rating: 5}); err == nil {
		t.Error("expected error for missing course")
	}
	if _, err := s.CreateReview(model.Review{StudentID: st2.ID, CourseID: c.ID, Rating: 5}); err == nil {
		t.Error("expected error for cancelled enrollment")
	}
	if _, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 0}); err == nil {
		t.Error("expected validation error for rating 0")
	}
	if _, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 6}); err == nil {
		t.Error("expected validation error for rating 6")
	}

	rev, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5, Comment: "很好"})
	if err != nil {
		t.Fatalf("create review: %v", err)
	}
	if rev.Rating != 5 {
		t.Errorf("rating = %d", rev.Rating)
	}
	if _, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 4}); err != store.ErrConflict {
		t.Errorf("duplicate review = %v, want ErrConflict", err)
	}
}

func TestCourseReports(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st1, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	st2, _ := s.CreateStudent(model.Student{Name: "Jerry", Email: "jerry@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st1.ID, CourseID: c.ID})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st2.ID, CourseID: c.ID})
	_, _ = s.CreateReview(model.Review{StudentID: st1.ID, CourseID: c.ID, Rating: 4})
	_, _ = s.CreateReview(model.Review{StudentID: st2.ID, CourseID: c.ID, Rating: 5})

	reports := s.CourseReports()
	if len(reports) != 1 {
		t.Fatalf("report count = %d, want 1", len(reports))
	}
	r := reports[0]
	if r.EnrollmentCount != 2 {
		t.Errorf("enrollment count = %d, want 2", r.EnrollmentCount)
	}
	if r.AvgRating != 4.5 {
		t.Errorf("avg rating = %v, want 4.5", r.AvgRating)
	}
	if r.CompletionRate != 0 {
		t.Errorf("completion rate = %v, want 0", r.CompletionRate)
	}
}

func TestInstructorReports(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	_, _ = s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 3})

	reports := s.InstructorReports()
	if len(reports) != 1 {
		t.Fatalf("report count = %d, want 1", len(reports))
	}
	r := reports[0]
	if r.CourseCount != 1 {
		t.Errorf("course count = %d, want 1", r.CourseCount)
	}
	if r.TotalEnrollment != 1 {
		t.Errorf("total enrollment = %d, want 1", r.TotalEnrollment)
	}
	if r.AvgRating != 3 {
		t.Errorf("avg rating = %v, want 3", r.AvgRating)
	}
}

func TestGlobalStats(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 200})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})

	gs := s.GlobalStats()
	if gs.StudentCount != 1 {
		t.Errorf("student count = %d, want 1", gs.StudentCount)
	}
	if gs.InstructorCount != 1 {
		t.Errorf("instructor count = %d, want 1", gs.InstructorCount)
	}
	if gs.CourseCount != 1 {
		t.Errorf("course count = %d, want 1", gs.CourseCount)
	}
	if gs.TotalEnrollment != 1 {
		t.Errorf("total enrollment = %d, want 1", gs.TotalEnrollment)
	}
	if gs.TotalRevenue != 200 {
		t.Errorf("total revenue = %d, want 200", gs.TotalRevenue)
	}
}

func TestExportSummary(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})

	sum := s.ExportSummary()
	if sum.Global.StudentCount != 1 {
		t.Errorf("global student count = %d", sum.Global.StudentCount)
	}
	if len(sum.Courses) != 1 {
		t.Errorf("courses count = %d", len(sum.Courses))
	}
	if len(sum.Instructors) != 1 {
		t.Errorf("instructors count = %d", len(sum.Instructors))
	}
}

func TestEmptyLists(t *testing.T) {
	s := newTestService()
	items, total, err := s.ListCourses(model.CourseFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list empty courses: %v", err)
	}
	if total != 0 || len(items) != 0 {
		t.Errorf("courses empty list = %d/%d", len(items), total)
	}
	items2, total2, err := s.ListEnrollments(model.EnrollmentFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list empty enrollments: %v", err)
	}
	if total2 != 0 || len(items2) != 0 {
		t.Errorf("enrollments empty list = %d/%d", len(items2), total2)
	}
}

func TestUpdateStudentConflict(t *testing.T) {
	s := newTestService()
	s1, _ := s.CreateStudent(model.Student{Name: "A", Email: "a@example.com"})
	s2, _ := s.CreateStudent(model.Student{Name: "B", Email: "b@example.com"})
	_, err := s.UpdateStudent(s1.ID, model.Student{Name: "A2", Email: s2.Email})
	if err != store.ErrConflict {
		t.Errorf("update conflict = %v, want ErrConflict", err)
	}
}

func TestListCoursesFilter(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c1, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go基础", Category: "编程", Price: 100})
	_, _ = s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Python基础", Category: "编程", Price: 200})
	_, _ = s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "设计", Category: "美术", Price: 50})

	items, total, err := s.ListCourses(model.CourseFilter{Category: "编程"}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	items, total, err = s.ListCourses(model.CourseFilter{Keyword: "Go"}, 1, 10)
	if err != nil {
		t.Fatalf("keyword filter: %v", err)
	}
	if total != 1 || items[0].ID != c1.ID {
		t.Errorf("keyword filter result = %d/%v", total, items)
	}
}

func TestListEnrollmentsFilter(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st1, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	st2, _ := s.CreateStudent(model.Student{Name: "Jerry", Email: "jerry@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st1.ID, CourseID: c.ID})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st2.ID, CourseID: c.ID})

	_, total, err := s.ListEnrollments(model.EnrollmentFilter{StudentID: st1.ID}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
}

func TestProgressNegativeWatched(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	_, err := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID, WatchedSeconds: -1})
	if err == nil {
		t.Error("expected validation error for negative watched_seconds")
	}
}

func TestDeleteCourseAfterCancelEnrollment(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	_, _ = s.UpdateEnrollment(e.ID, model.Enrollment{Status: model.EnrollmentStatusCancelled})
	if err := s.DeleteCourse(c.ID); err != nil {
		t.Fatalf("delete course after cancel: %v", err)
	}
	if _, err := s.GetCourse(c.ID); err != store.ErrNotFound {
		t.Errorf("after delete = %v, want ErrNotFound", err)
	}
}

func TestReviewUpdate(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	r, _ := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5, Comment: "很好"})
	updated, err := s.UpdateReview(r.ID, model.Review{Rating: 3, Comment: "一般"})
	if err != nil {
		t.Fatalf("update review: %v", err)
	}
	if updated.Rating != 3 {
		t.Errorf("rating = %d, want 3", updated.Rating)
	}
}

func TestGetMissingEntities(t *testing.T) {
	s := newTestService()
	if _, err := s.GetInstructor("x"); err != store.ErrNotFound {
		t.Errorf("get missing instructor = %v", err)
	}
	if _, err := s.GetStudent("x"); err != store.ErrNotFound {
		t.Errorf("get missing student = %v", err)
	}
	if _, err := s.GetCourse("x"); err != store.ErrNotFound {
		t.Errorf("get missing course = %v", err)
	}
	if _, err := s.GetChapter("x"); err != store.ErrNotFound {
		t.Errorf("get missing chapter = %v", err)
	}
	if _, err := s.GetEnrollment("x"); err != store.ErrNotFound {
		t.Errorf("get missing enrollment = %v", err)
	}
	if _, err := s.GetProgress("x"); err != store.ErrNotFound {
		t.Errorf("get missing progress = %v", err)
	}
	if _, err := s.GetReview("x"); err != store.ErrNotFound {
		t.Errorf("get missing review = %v", err)
	}
}

func TestAutoCompleteWithNoChapters(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	e2, _ := s.store.GetEnrollment(e.ID)
	if e2.Status != model.EnrollmentStatusActive {
		t.Errorf("status = %s, want active", e2.Status)
	}
}

func TestCourseReportsEmpty(t *testing.T) {
	s := newTestService()
	reports := s.CourseReports()
	if len(reports) != 0 {
		t.Errorf("empty reports = %d", len(reports))
	}
}

func TestInstructorReportsEmpty(t *testing.T) {
	s := newTestService()
	_, _ = s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	reports := s.InstructorReports()
	if len(reports) != 1 {
		t.Fatalf("report count = %d", len(reports))
	}
	if reports[0].CourseCount != 0 {
		t.Errorf("course count = %d", reports[0].CourseCount)
	}
}

func TestListReviewsFilter(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	_, _ = s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5})

	_, total, err := s.ListReviews(model.ReviewFilter{MinRating: 4, MaxRating: 5}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d", total)
	}
	_, total, err = s.ListReviews(model.ReviewFilter{MinRating: 1, MaxRating: 2}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 0 {
		t.Errorf("total = %d", total)
	}
}

func TestGlobalStatsZeroRevenue(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 0})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	gs := s.GlobalStats()
	if gs.TotalRevenue != 0 {
		t.Errorf("revenue = %d, want 0", gs.TotalRevenue)
	}
}

func TestListChaptersByCourseFilter(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c1, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	c2, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Python", Category: "编程", Price: 100})
	_, _ = s.CreateChapter(model.Chapter{CourseID: c1.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	_, _ = s.CreateChapter(model.Chapter{CourseID: c2.ID, Title: "Ch2", Seq: 1, DurationSeconds: 60})
	items, total, err := s.ListChapters(model.ChapterFilter{CourseID: c1.ID}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if items[0].Title != "Ch1" {
		t.Errorf("title = %s", items[0].Title)
	}
}

func TestDeleteStudentAndInstructor(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	if err := s.DeleteInstructor(ins.ID); err != nil {
		t.Fatalf("delete instructor: %v", err)
	}
	if err := s.DeleteStudent(st.ID); err != nil {
		t.Fatalf("delete student: %v", err)
	}
	if _, err := s.GetInstructor(ins.ID); err != store.ErrNotFound {
		t.Errorf("after delete instructor = %v", err)
	}
	if _, err := s.GetStudent(st.ID); err != store.ErrNotFound {
		t.Errorf("after delete student = %v", err)
	}
}

func TestReviewMissingEnrollment(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	if _, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 5}); err == nil {
		t.Error("expected error for missing enrollment")
	}
}

func TestCourseFilterMinMaxPrice(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	_, _ = s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Cheap", Category: "编程", Price: 50})
	_, _ = s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Mid", Category: "编程", Price: 150})
	_, _ = s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Expensive", Category: "编程", Price: 300})

	items, total, err := s.ListCourses(model.CourseFilter{MinPrice: 100, MaxPrice: 200}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if items[0].Title != "Mid" {
		t.Errorf("title = %s", items[0].Title)
	}
}

func TestEnrollmentByStudentFilter(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c1, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	c2, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Python", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c1, _ = s.UpdateCourse(c1.ID, model.Course{Title: c1.Title, Category: c1.Category, Price: c1.Price, Status: model.CourseStatusPublished})
	c2, _ = s.UpdateCourse(c2.ID, model.Course{Title: c2.Title, Category: c2.Category, Price: c2.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c1.ID})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c2.ID})

	_, total, err := s.ListEnrollments(model.EnrollmentFilter{StudentID: st.ID}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
}

func TestUpdateProgressInvalidStatus(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	p, _ := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID})
	if _, err := s.UpdateProgress(p.ID, model.Progress{Status: "invalid"}); err == nil {
		t.Error("expected validation error for invalid status")
	}
}

func TestListStudentsKeywordFilter(t *testing.T) {
	s := newTestService()
	_, _ = s.CreateStudent(model.Student{Name: "Alice", Email: "alice@example.com"})
	_, _ = s.CreateStudent(model.Student{Name: "Bob", Email: "bob@test.com"})
	_, total, err := s.ListStudents(model.StudentFilter{Keyword: "alice"}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
}

func TestListInstructorsKeywordFilter(t *testing.T) {
	s := newTestService()
	_, _ = s.CreateInstructor(model.Instructor{Name: "Alice", Title: "高级讲师"})
	_, _ = s.CreateInstructor(model.Instructor{Name: "Bob", Title: "初级讲师"})
	_, total, err := s.ListInstructors(model.InstructorFilter{Keyword: "高级"}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	_, total, err = s.ListInstructors(model.InstructorFilter{Keyword: "Alice"}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
}

func TestCourseCompletionRate(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st1, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	st2, _ := s.CreateStudent(model.Student{Name: "Jerry", Email: "jerry@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e1, _ := s.CreateEnrollment(model.Enrollment{StudentID: st1.ID, CourseID: c.ID})
	e2, _ := s.CreateEnrollment(model.Enrollment{StudentID: st2.ID, CourseID: c.ID})
	ch, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	p1, _ := s.CreateProgress(model.Progress{EnrollmentID: e1.ID, ChapterID: ch.ID})
	p2, _ := s.CreateProgress(model.Progress{EnrollmentID: e2.ID, ChapterID: ch.ID})
	_, _ = s.UpdateProgress(p1.ID, model.Progress{Status: model.ProgressStatusCompleted, WatchedSeconds: 60})
	_, _ = s.UpdateProgress(p2.ID, model.Progress{Status: model.ProgressStatusCompleted, WatchedSeconds: 60})

	reports := s.CourseReports()
	if len(reports) != 1 {
		t.Fatalf("report count = %d", len(reports))
	}
	if reports[0].CompletionRate != 1.0 {
		t.Errorf("completion rate = %v, want 1.0", reports[0].CompletionRate)
	}
}

func TestProgressPagination(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	for i := 0; i < 5; i++ {
		ch, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch" + string(rune('0'+i)), Seq: i + 1, DurationSeconds: 60})
		_, _ = s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID})
	}
	items, total, err := s.ListProgress(model.ProgressFilter{EnrollmentID: e.ID}, 1, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(items) != 2 {
		t.Errorf("len = %d, want 2", len(items))
	}
}

func TestChapterSorting(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	_, _ = s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch2", Seq: 2, DurationSeconds: 60})
	_, _ = s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	items, _, err := s.ListChapters(model.ChapterFilter{CourseID: c.ID}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len = %d", len(items))
	}
	if items[0].Seq != 1 || items[1].Seq != 2 {
		t.Errorf("order = %d, %d", items[0].Seq, items[1].Seq)
	}
}

func TestUpdateInstructorNotFound(t *testing.T) {
	s := newTestService()
	if _, err := s.UpdateInstructor("x", model.Instructor{Name: "A", Title: "T"}); err != store.ErrNotFound {
		t.Errorf("update missing = %v", err)
	}
}

func TestUpdateStudentNotFound(t *testing.T) {
	s := newTestService()
	if _, err := s.UpdateStudent("x", model.Student{Name: "A", Email: "a@b.com"}); err != store.ErrNotFound {
		t.Errorf("update missing = %v", err)
	}
}

func TestUpdateCourseNotFound(t *testing.T) {
	s := newTestService()
	if _, err := s.UpdateCourse("x", model.Course{Title: "Go", Category: "编程", Price: 100}); err != store.ErrNotFound {
		t.Errorf("update missing = %v", err)
	}
}

func TestUpdateChapterNotFound(t *testing.T) {
	s := newTestService()
	if _, err := s.UpdateChapter("x", model.Chapter{CourseID: "c1", Title: "Ch", Seq: 1}); err != store.ErrNotFound {
		t.Errorf("update missing = %v", err)
	}
}

func TestUpdateEnrollmentNotFound(t *testing.T) {
	s := newTestService()
	if _, err := s.UpdateEnrollment("x", model.Enrollment{Status: model.EnrollmentStatusCompleted}); err != store.ErrNotFound {
		t.Errorf("update missing = %v", err)
	}
}

func TestUpdateReviewNotFound(t *testing.T) {
	s := newTestService()
	if _, err := s.UpdateReview("x", model.Review{Rating: 3}); err != store.ErrNotFound {
		t.Errorf("update missing = %v", err)
	}
}

func TestDeleteInstructorNotFound(t *testing.T) {
	s := newTestService()
	if err := s.DeleteInstructor("x"); err != store.ErrNotFound {
		t.Errorf("delete missing = %v", err)
	}
}

func TestDeleteStudentNotFound(t *testing.T) {
	s := newTestService()
	if err := s.DeleteStudent("x"); err != store.ErrNotFound {
		t.Errorf("delete missing = %v", err)
	}
}

func TestDeleteCourseNotFound(t *testing.T) {
	s := newTestService()
	if err := s.DeleteCourse("x"); err != store.ErrNotFound {
		t.Errorf("delete missing = %v", err)
	}
}

func TestDeleteChapterNotFound(t *testing.T) {
	s := newTestService()
	if err := s.DeleteChapter("x"); err != store.ErrNotFound {
		t.Errorf("delete missing = %v", err)
	}
}

func TestDeleteEnrollmentNotFound(t *testing.T) {
	s := newTestService()
	if err := s.DeleteEnrollment("x"); err != store.ErrNotFound {
		t.Errorf("delete missing = %v", err)
	}
}

func TestDeleteProgressNotFound(t *testing.T) {
	s := newTestService()
	if err := s.DeleteProgress("x"); err != store.ErrNotFound {
		t.Errorf("delete missing = %v", err)
	}
}

func TestDeleteReviewNotFound(t *testing.T) {
	s := newTestService()
	if err := s.DeleteReview("x"); err != store.ErrNotFound {
		t.Errorf("delete missing = %v", err)
	}
}

func TestEnrollmentPaginationBoundary(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	for i := 0; i < 3; i++ {
		st, _ := s.CreateStudent(model.Student{Name: "S" + string(rune('0'+i)), Email: "s" + string(rune('0'+i)) + "@example.com"})
		_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	}
	items, total, err := s.ListEnrollments(model.EnrollmentFilter{}, 2, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}
	if len(items) != 1 {
		t.Errorf("len = %d, want 1", len(items))
	}
}

func TestListReviewsEmpty(t *testing.T) {
	s := newTestService()
	items, total, err := s.ListReviews(model.ReviewFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 0 || len(items) != 0 {
		t.Errorf("empty = %d/%d", len(items), total)
	}
}

func TestExportSummaryEmpty(t *testing.T) {
	s := newTestService()
	sum := s.ExportSummary()
	if sum.Global.StudentCount != 0 {
		t.Errorf("student count = %d", sum.Global.StudentCount)
	}
	if len(sum.Courses) != 0 {
		t.Errorf("courses = %d", len(sum.Courses))
	}
	if len(sum.Instructors) != 0 {
		t.Errorf("instructors = %d", len(sum.Instructors))
	}
}

func TestAutoCompleteOnlyActiveEnrollment(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e, _ := s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	ch, _ := s.CreateChapter(model.Chapter{CourseID: c.ID, Title: "Ch1", Seq: 1, DurationSeconds: 60})
	p, _ := s.CreateProgress(model.Progress{EnrollmentID: e.ID, ChapterID: ch.ID})
	_, _ = s.UpdateEnrollment(e.ID, model.Enrollment{Status: model.EnrollmentStatusCancelled})
	_, _ = s.UpdateProgress(p.ID, model.Progress{Status: model.ProgressStatusCompleted, WatchedSeconds: 60})
	e2, _ := s.store.GetEnrollment(e.ID)
	if e2.Status != model.EnrollmentStatusCancelled {
		t.Errorf("status = %s, want cancelled", e2.Status)
	}
}

func TestCreateChapterMissingCourse(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateChapter(model.Chapter{CourseID: "x", Title: "Ch", Seq: 1}); err == nil {
		t.Error("expected error for missing course")
	}
}

func TestCreateEnrollmentMissingStudent(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: "x", CourseID: c.ID}); err == nil {
		t.Error("expected error for missing student")
	}
}

func TestCreateReviewInvalidRatingBoundary(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c.ID})
	if _, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: -1}); err == nil {
		t.Error("expected error for rating -1")
	}
	if _, err := s.CreateReview(model.Review{StudentID: st.ID, CourseID: c.ID, Rating: 10}); err == nil {
		t.Error("expected error for rating 10")
	}
}

func TestListCoursesStatusFilter(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	_, _ = s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Draft", Category: "编程", Price: 100})
	c2, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Published", Category: "编程", Price: 100})
	_, _ = s.UpdateCourse(c2.ID, model.Course{Title: c2.Title, Category: c2.Category, Price: c2.Price, Status: model.CourseStatusPublished})
	items, total, err := s.ListCourses(model.CourseFilter{Status: model.CourseStatusPublished}, 1, 10)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if items[0].Title != "Published" {
		t.Errorf("title = %s", items[0].Title)
	}
}

func TestInstructorReportMultipleCourses(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c1, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	c2, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Python", Category: "编程", Price: 200})
	st, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	c1, _ = s.UpdateCourse(c1.ID, model.Course{Title: c1.Title, Category: c1.Category, Price: c1.Price, Status: model.CourseStatusPublished})
	c2, _ = s.UpdateCourse(c2.ID, model.Course{Title: c2.Title, Category: c2.Category, Price: c2.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c1.ID})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st.ID, CourseID: c2.ID})
	_, _ = s.CreateReview(model.Review{StudentID: st.ID, CourseID: c1.ID, Rating: 5})
	_, _ = s.CreateReview(model.Review{StudentID: st.ID, CourseID: c2.ID, Rating: 3})

	reports := s.InstructorReports()
	if len(reports) != 1 {
		t.Fatalf("report count = %d", len(reports))
	}
	r := reports[0]
	if r.CourseCount != 2 {
		t.Errorf("course count = %d, want 2", r.CourseCount)
	}
	if r.TotalEnrollment != 2 {
		t.Errorf("total enrollment = %d, want 2", r.TotalEnrollment)
	}
	if r.AvgRating != 4.0 {
		t.Errorf("avg rating = %v, want 4.0", r.AvgRating)
	}
}

func TestGlobalStatsMultipleEntities(t *testing.T) {
	s := newTestService()
	ins1, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	ins2, _ := s.CreateInstructor(model.Instructor{Name: "B", Title: "T"})
	c1, _ := s.CreateCourse(model.Course{InstructorID: ins1.ID, Title: "Go", Category: "编程", Price: 100})
	c2, _ := s.CreateCourse(model.Course{InstructorID: ins2.ID, Title: "Python", Category: "编程", Price: 200})
	st1, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	st2, _ := s.CreateStudent(model.Student{Name: "Jerry", Email: "jerry@example.com"})
	c1, _ = s.UpdateCourse(c1.ID, model.Course{Title: c1.Title, Category: c1.Category, Price: c1.Price, Status: model.CourseStatusPublished})
	c2, _ = s.UpdateCourse(c2.ID, model.Course{Title: c2.Title, Category: c2.Category, Price: c2.Price, Status: model.CourseStatusPublished})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st1.ID, CourseID: c1.ID})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st2.ID, CourseID: c2.ID})

	gs := s.GlobalStats()
	if gs.StudentCount != 2 {
		t.Errorf("student count = %d, want 2", gs.StudentCount)
	}
	if gs.InstructorCount != 2 {
		t.Errorf("instructor count = %d, want 2", gs.InstructorCount)
	}
	if gs.CourseCount != 2 {
		t.Errorf("course count = %d, want 2", gs.CourseCount)
	}
	if gs.TotalEnrollment != 2 {
		t.Errorf("total enrollment = %d, want 2", gs.TotalEnrollment)
	}
	if gs.TotalRevenue != 300 {
		t.Errorf("total revenue = %d, want 300", gs.TotalRevenue)
	}
}

func TestCourseReportWithCancelledEnrollment(t *testing.T) {
	s := newTestService()
	ins, _ := s.CreateInstructor(model.Instructor{Name: "A", Title: "T"})
	c, _ := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go", Category: "编程", Price: 100})
	st1, _ := s.CreateStudent(model.Student{Name: "Tom", Email: "tom@example.com"})
	st2, _ := s.CreateStudent(model.Student{Name: "Jerry", Email: "jerry@example.com"})
	c, _ = s.UpdateCourse(c.ID, model.Course{Title: c.Title, Category: c.Category, Price: c.Price, Status: model.CourseStatusPublished})
	e1, _ := s.CreateEnrollment(model.Enrollment{StudentID: st1.ID, CourseID: c.ID})
	_, _ = s.CreateEnrollment(model.Enrollment{StudentID: st2.ID, CourseID: c.ID})
	_, _ = s.UpdateEnrollment(e1.ID, model.Enrollment{Status: model.EnrollmentStatusCancelled})
	reports := s.CourseReports()
	if len(reports) != 1 {
		t.Fatalf("report count = %d", len(reports))
	}
	if reports[0].EnrollmentCount != 2 {
		t.Errorf("enrollment count = %d, want 2", reports[0].EnrollmentCount)
	}
	if reports[0].CompletionRate != 0 {
		t.Errorf("completion rate = %v, want 0", reports[0].CompletionRate)
	}
}

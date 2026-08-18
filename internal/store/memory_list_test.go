package store

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"onlineedu/internal/model"
)

// 以下用例覆盖各实体的 List 全量/按外键子集查询，以及唯一性查找的缺失路径。

func TestListInstructors(t *testing.T) {
	s := NewMemoryStore()
	if got := s.ListInstructors(); len(got) != 0 {
		t.Fatalf("empty list length = %d, want 0", len(got))
	}
	ids := []string{"i1", "i2", "i3"}
	for _, id := range ids {
		if err := s.CreateInstructor(&model.Instructor{ID: id, Name: "讲师" + id, Title: "高级", CreatedAt: time.Now()}); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	list := s.ListInstructors()
	if len(list) != 3 {
		t.Fatalf("list length = %d, want 3", len(list))
	}
	seen := map[string]bool{}
	for _, v := range list {
		seen[v.ID] = true
	}
	for _, id := range ids {
		if !seen[id] {
			t.Errorf("missing instructor %s in list", id)
		}
	}
}

func TestListStudents(t *testing.T) {
	s := NewMemoryStore()
	for i := 1; i <= 4; i++ {
		id := fmt.Sprintf("s%d", i)
		if err := s.CreateStudent(&model.Student{ID: id, Name: "学生" + id, Email: id + "@example.com", CreatedAt: time.Now()}); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	list := s.ListStudents()
	if len(list) != 4 {
		t.Fatalf("list length = %d, want 4", len(list))
	}
}

func TestListCourses(t *testing.T) {
	s := NewMemoryStore()
	for i := 1; i <= 3; i++ {
		id := fmt.Sprintf("c%d", i)
		if err := s.CreateCourse(&model.Course{ID: id, InstructorID: "i1", Title: "课程" + id, Category: "编程", Price: 1000, Status: model.CourseStatusPublished, CreatedAt: time.Now()}); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	list := s.ListCourses()
	if len(list) != 3 {
		t.Fatalf("list length = %d, want 3", len(list))
	}
}

func TestListChaptersByCourseSubset(t *testing.T) {
	s := NewMemoryStore()
	courses := []string{"c1", "c2"}
	for _, cid := range courses {
		for i := 1; i <= 2; i++ {
			ch := &model.Chapter{ID: fmt.Sprintf("%s-ch%d", cid, i), CourseID: cid, Title: "章", Seq: i, DurationSeconds: 60, CreatedAt: time.Now()}
			if err := s.CreateChapter(ch); err != nil {
				t.Fatalf("create chapter: %v", err)
			}
		}
	}
	if got := s.ListChapters(); len(got) != 4 {
		t.Fatalf("all chapters = %d, want 4", len(got))
	}
	c1 := s.ListChaptersByCourse("c1")
	if len(c1) != 2 {
		t.Fatalf("chapters by c1 = %d, want 2", len(c1))
	}
	for _, ch := range c1 {
		if ch.CourseID != "c1" {
			t.Errorf("chapter %s belongs to %s, want c1", ch.ID, ch.CourseID)
		}
	}
	if got := s.ListChaptersByCourse("c-unknown"); len(got) != 0 {
		t.Errorf("unknown course chapters = %d, want 0", len(got))
	}
}

func TestListEnrollmentsByCourseAndStudent(t *testing.T) {
	s := NewMemoryStore()
	rows := []struct{ id, student, course string }{
		{"e1", "s1", "c1"},
		{"e2", "s2", "c1"},
		{"e3", "s1", "c2"},
	}
	for _, r := range rows {
		e := &model.Enrollment{ID: r.id, StudentID: r.student, CourseID: r.course, Status: model.EnrollmentStatusActive, CreatedAt: time.Now()}
		if err := s.CreateEnrollment(e); err != nil {
			t.Fatalf("create %s: %v", r.id, err)
		}
	}
	if got := s.ListEnrollments(); len(got) != 3 {
		t.Fatalf("all = %d, want 3", len(got))
	}
	if got := s.ListEnrollmentsByCourse("c1"); len(got) != 2 {
		t.Fatalf("by course c1 = %d, want 2", len(got))
	}
	if got := s.ListEnrollmentsByStudent("s1"); len(got) != 2 {
		t.Fatalf("by student s1 = %d, want 2", len(got))
	}
	if got := s.ListEnrollmentsByCourse("c-unknown"); len(got) != 0 {
		t.Errorf("unknown course = %d, want 0", len(got))
	}
}

func TestListProgressByEnrollment(t *testing.T) {
	s := NewMemoryStore()
	for i := 1; i <= 3; i++ {
		p := &model.Progress{ID: fmt.Sprintf("p%d", i), EnrollmentID: "e1", ChapterID: fmt.Sprintf("ch%d", i), Status: model.ProgressStatusNotStarted, UpdatedAt: time.Now()}
		if err := s.CreateProgress(p); err != nil {
			t.Fatalf("create %s: %v", p.ID, err)
		}
	}
	if got := s.ListProgress(); len(got) != 3 {
		t.Fatalf("all = %d, want 3", len(got))
	}
	if got := s.ListProgressByEnrollment("e1"); len(got) != 3 {
		t.Fatalf("by enrollment = %d, want 3", len(got))
	}
	if got := s.ListProgressByEnrollment("e-unknown"); len(got) != 0 {
		t.Errorf("unknown enrollment = %d, want 0", len(got))
	}
}

func TestListReviewsByCourse(t *testing.T) {
	s := NewMemoryStore()
	for i := 1; i <= 3; i++ {
		r := &model.Review{ID: fmt.Sprintf("r%d", i), StudentID: fmt.Sprintf("s%d", i), CourseID: "c1", Rating: 5, CreatedAt: time.Now()}
		if err := s.CreateReview(r); err != nil {
			t.Fatalf("create %s: %v", r.ID, err)
		}
	}
	if got := s.ListReviews(); len(got) != 3 {
		t.Fatalf("all = %d, want 3", len(got))
	}
	if got := s.ListReviewsByCourse("c1"); len(got) != 3 {
		t.Fatalf("by course = %d, want 3", len(got))
	}
	if got := s.ListReviewsByCourse("c-unknown"); len(got) != 0 {
		t.Errorf("unknown course = %d, want 0", len(got))
	}
}

func TestLookupByCompositeKeyNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetEnrollmentByStudentCourse("s1", "c1"); err != ErrNotFound {
		t.Errorf("enrollment lookup = %v, want ErrNotFound", err)
	}
	if _, err := s.GetProgressByEnrollmentChapter("e1", "ch1"); err != ErrNotFound {
		t.Errorf("progress lookup = %v, want ErrNotFound", err)
	}
	if _, err := s.GetReviewByStudentCourse("s1", "c1"); err != ErrNotFound {
		t.Errorf("review lookup = %v, want ErrNotFound", err)
	}
}

func TestListAfterDelete(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateStudent(&model.Student{ID: "s1", Name: "Tom", Email: "t@e.com", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateStudent(&model.Student{ID: "s2", Name: "Jerry", Email: "j@e.com", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteStudent("s1"); err != nil {
		t.Fatal(err)
	}
	list := s.ListStudents()
	if len(list) != 1 || list[0].ID != "s2" {
		t.Errorf("list after delete = %v, want only s2", list)
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := NewMemoryStore()
	var wg sync.WaitGroup
	for g := 0; g < 20; g++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				id := fmt.Sprintf("stu-%d-%d", n, i)
				_ = s.CreateStudent(&model.Student{ID: id, Name: "并发", Email: id + "@e.com", CreatedAt: time.Now()})
				_, _ = s.GetStudent(id)
				_ = s.ListStudents()
			}
		}(g)
	}
	wg.Wait()
	if len(s.ListStudents()) != 20*20 {
		t.Fatalf("concurrent create count = %d, want %d", len(s.ListStudents()), 400)
	}
}

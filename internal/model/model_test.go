package model

import (
	"testing"
	"time"
)

func TestInstructorValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   Instructor
		wantErr bool
	}{
		{"valid", Instructor{Name: "Alice", Title: "讲师"}, false},
		{"empty name", Instructor{Name: "", Title: "讲师"}, true},
		{"empty title", Instructor{Name: "Alice", Title: ""}, true},
		{"whitespace name", Instructor{Name: "   ", Title: "讲师"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestInstructorFilterMatch(t *testing.T) {
	ins := &Instructor{ID: "i1", Name: "Alice", Title: "高级讲师"}
	if !(InstructorFilter{Keyword: ""}).Match(ins) {
		t.Error("empty keyword should match")
	}
	if !(InstructorFilter{Keyword: "Alice"}).Match(ins) {
		t.Error("name keyword should match")
	}
	if !(InstructorFilter{Keyword: "高级"}).Match(ins) {
		t.Error("title keyword should match")
	}
	if (InstructorFilter{Keyword: "Bob"}).Match(ins) {
		t.Error("non-matching keyword should not match")
	}
}

func TestStudentValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   Student
		wantErr bool
	}{
		{"valid", Student{Name: "Tom", Email: "tom@example.com"}, false},
		{"empty name", Student{Name: "", Email: "tom@example.com"}, true},
		{"empty email", Student{Name: "Tom", Email: ""}, true},
		{"bad email", Student{Name: "Tom", Email: "not-email"}, true},
		{"whitespace", Student{Name: "   ", Email: "tom@example.com"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestStudentFilterMatch(t *testing.T) {
	st := &Student{ID: "s1", Name: "Tom", Email: "tom@example.com"}
	if !(StudentFilter{Keyword: ""}).Match(st) {
		t.Error("empty keyword should match")
	}
	if !(StudentFilter{Keyword: "Tom"}).Match(st) {
		t.Error("name keyword should match")
	}
	if !(StudentFilter{Keyword: "tom@example"}).Match(st) {
		t.Error("email keyword should match")
	}
	if (StudentFilter{Keyword: "Jerry"}).Match(st) {
		t.Error("non-matching keyword should not match")
	}
}

func TestCourseValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   Course
		wantErr bool
	}{
		{"valid", Course{Title: "Go", Category: "编程", Price: 100, Status: CourseStatusDraft}, false},
		{"empty title", Course{Title: "", Category: "编程", Price: 100}, true},
		{"empty category", Course{Title: "Go", Category: "", Price: 100}, true},
		{"negative price", Course{Title: "Go", Category: "编程", Price: -1}, true},
		{"zero price", Course{Title: "Go", Category: "编程", Price: 0}, false},
		{"default status", Course{Title: "Go", Category: "编程", Price: 100, Status: ""}, false},
		{"invalid status", Course{Title: "Go", Category: "编程", Price: 100, Status: "bad"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestCanTransitionCourse(t *testing.T) {
	cases := []struct {
		from string
		to   string
		ok   bool
	}{
		{CourseStatusDraft, CourseStatusPublished, true},
		{CourseStatusDraft, CourseStatusArchived, false},
		{CourseStatusDraft, CourseStatusDraft, true},
		{CourseStatusPublished, CourseStatusArchived, true},
		{CourseStatusPublished, CourseStatusDraft, false},
		{CourseStatusPublished, CourseStatusPublished, true},
		{CourseStatusArchived, CourseStatusDraft, false},
		{CourseStatusArchived, CourseStatusPublished, false},
		{"invalid", CourseStatusPublished, false},
	}
	for _, tc := range cases {
		got := CanTransitionCourse(tc.from, tc.to)
		if got != tc.ok {
			t.Errorf("CanTransitionCourse(%s, %s) = %v, want %v", tc.from, tc.to, got, tc.ok)
		}
	}
}

func TestCourseFilterMatch(t *testing.T) {
	c := &Course{ID: "c1", InstructorID: "i1", Title: "Go基础", Category: "编程", Price: 100, Status: CourseStatusPublished}
	if !(CourseFilter{}).Match(c) {
		t.Error("empty filter should match")
	}
	if !(CourseFilter{Category: "编程"}).Match(c) {
		t.Error("category match")
	}
	if (CourseFilter{Category: "美术"}).Match(c) {
		t.Error("wrong category")
	}
	if !(CourseFilter{Status: CourseStatusPublished}).Match(c) {
		t.Error("status match")
	}
	if (CourseFilter{Status: CourseStatusDraft}).Match(c) {
		t.Error("wrong status")
	}
	if !(CourseFilter{InstructorID: "i1"}).Match(c) {
		t.Error("instructor match")
	}
	if (CourseFilter{InstructorID: "i2"}).Match(c) {
		t.Error("wrong instructor")
	}
	if !(CourseFilter{Keyword: "Go"}).Match(c) {
		t.Error("keyword match")
	}
	if (CourseFilter{Keyword: "Python"}).Match(c) {
		t.Error("wrong keyword")
	}
	if !(CourseFilter{MinPrice: 50, MaxPrice: 150}).Match(c) {
		t.Error("price range match")
	}
	if (CourseFilter{MinPrice: 200}).Match(c) {
		t.Error("price too low")
	}
	if (CourseFilter{MaxPrice: 50}).Match(c) {
		t.Error("price too high")
	}
}

func TestChapterValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   Chapter
		wantErr bool
	}{
		{"valid", Chapter{CourseID: "c1", Title: "Ch1", Seq: 1, DurationSeconds: 60}, false},
		{"empty course", Chapter{CourseID: "", Title: "Ch1", Seq: 1}, true},
		{"empty title", Chapter{CourseID: "c1", Title: "", Seq: 1}, true},
		{"seq zero", Chapter{CourseID: "c1", Title: "Ch1", Seq: 0}, true},
		{"negative duration", Chapter{CourseID: "c1", Title: "Ch1", Seq: 1, DurationSeconds: -1}, true},
		{"zero duration", Chapter{CourseID: "c1", Title: "Ch1", Seq: 1, DurationSeconds: 0}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestChapterFilterMatch(t *testing.T) {
	ch := &Chapter{ID: "ch1", CourseID: "c1", Title: "第1章"}
	if !(ChapterFilter{}).Match(ch) {
		t.Error("empty filter should match")
	}
	if !(ChapterFilter{CourseID: "c1"}).Match(ch) {
		t.Error("course_id match")
	}
	if (ChapterFilter{CourseID: "c2"}).Match(ch) {
		t.Error("wrong course_id")
	}
	if !(ChapterFilter{Keyword: "第1"}).Match(ch) {
		t.Error("keyword match")
	}
	if (ChapterFilter{Keyword: "第2"}).Match(ch) {
		t.Error("wrong keyword")
	}
}

func TestEnrollmentValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   Enrollment
		wantErr bool
	}{
		{"valid", Enrollment{StudentID: "s1", CourseID: "c1"}, false},
		{"empty student", Enrollment{StudentID: "", CourseID: "c1"}, true},
		{"empty course", Enrollment{StudentID: "s1", CourseID: ""}, true},
		{"default status", Enrollment{StudentID: "s1", CourseID: "c1", Status: ""}, false},
		{"invalid status", Enrollment{StudentID: "s1", CourseID: "c1", Status: "bad"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestCanTransitionEnrollment(t *testing.T) {
	cases := []struct {
		from string
		to   string
		ok   bool
	}{
		{EnrollmentStatusActive, EnrollmentStatusCompleted, true},
		{EnrollmentStatusActive, EnrollmentStatusCancelled, true},
		{EnrollmentStatusActive, EnrollmentStatusActive, true},
		{EnrollmentStatusCompleted, EnrollmentStatusCancelled, false},
		{EnrollmentStatusCompleted, EnrollmentStatusActive, false},
		{EnrollmentStatusCancelled, EnrollmentStatusActive, false},
		{EnrollmentStatusCancelled, EnrollmentStatusCompleted, false},
		{"invalid", EnrollmentStatusActive, false},
	}
	for _, tc := range cases {
		got := CanTransitionEnrollment(tc.from, tc.to)
		if got != tc.ok {
			t.Errorf("CanTransitionEnrollment(%s, %s) = %v, want %v", tc.from, tc.to, got, tc.ok)
		}
	}
}

func TestEnrollmentFilterMatch(t *testing.T) {
	e := &Enrollment{ID: "e1", StudentID: "s1", CourseID: "c1", Status: EnrollmentStatusActive}
	if !(EnrollmentFilter{}).Match(e) {
		t.Error("empty filter should match")
	}
	if !(EnrollmentFilter{StudentID: "s1"}).Match(e) {
		t.Error("student match")
	}
	if (EnrollmentFilter{StudentID: "s2"}).Match(e) {
		t.Error("wrong student")
	}
	if !(EnrollmentFilter{CourseID: "c1"}).Match(e) {
		t.Error("course match")
	}
	if (EnrollmentFilter{CourseID: "c2"}).Match(e) {
		t.Error("wrong course")
	}
	if !(EnrollmentFilter{Status: EnrollmentStatusActive}).Match(e) {
		t.Error("status match")
	}
	if (EnrollmentFilter{Status: EnrollmentStatusCompleted}).Match(e) {
		t.Error("wrong status")
	}
}

func TestProgressValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   Progress
		wantErr bool
	}{
		{"valid", Progress{EnrollmentID: "e1", ChapterID: "ch1", WatchedSeconds: 0}, false},
		{"empty enrollment", Progress{EnrollmentID: "", ChapterID: "ch1"}, true},
		{"empty chapter", Progress{EnrollmentID: "e1", ChapterID: ""}, true},
		{"negative watched", Progress{EnrollmentID: "e1", ChapterID: "ch1", WatchedSeconds: -1}, true},
		{"invalid status", Progress{EnrollmentID: "e1", ChapterID: "ch1", Status: "bad"}, true},
		{"default status", Progress{EnrollmentID: "e1", ChapterID: "ch1", Status: ""}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestProgressFilterMatch(t *testing.T) {
	p := &Progress{ID: "p1", EnrollmentID: "e1", ChapterID: "ch1", Status: ProgressStatusInProgress}
	if !(ProgressFilter{}).Match(p) {
		t.Error("empty filter should match")
	}
	if !(ProgressFilter{EnrollmentID: "e1"}).Match(p) {
		t.Error("enrollment match")
	}
	if (ProgressFilter{EnrollmentID: "e2"}).Match(p) {
		t.Error("wrong enrollment")
	}
	if !(ProgressFilter{ChapterID: "ch1"}).Match(p) {
		t.Error("chapter match")
	}
	if (ProgressFilter{ChapterID: "ch2"}).Match(p) {
		t.Error("wrong chapter")
	}
	if !(ProgressFilter{Status: ProgressStatusInProgress}).Match(p) {
		t.Error("status match")
	}
	if (ProgressFilter{Status: ProgressStatusCompleted}).Match(p) {
		t.Error("wrong status")
	}
}

func TestReviewValidate(t *testing.T) {
	cases := []struct {
		name    string
		input   Review
		wantErr bool
	}{
		{"valid", Review{StudentID: "s1", CourseID: "c1", Rating: 5}, false},
		{"empty student", Review{StudentID: "", CourseID: "c1", Rating: 5}, true},
		{"empty course", Review{StudentID: "s1", CourseID: "", Rating: 5}, true},
		{"rating 0", Review{StudentID: "s1", CourseID: "c1", Rating: 0}, true},
		{"rating 1", Review{StudentID: "s1", CourseID: "c1", Rating: 1}, false},
		{"rating 5", Review{StudentID: "s1", CourseID: "c1", Rating: 5}, false},
		{"rating 6", Review{StudentID: "s1", CourseID: "c1", Rating: 6}, true},
		{"rating -1", Review{StudentID: "s1", CourseID: "c1", Rating: -1}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()
			if tc.wantErr && err == nil {
				t.Error("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestReviewFilterMatch(t *testing.T) {
	r := &Review{ID: "r1", StudentID: "s1", CourseID: "c1", Rating: 4}
	if !(ReviewFilter{}).Match(r) {
		t.Error("empty filter should match")
	}
	if !(ReviewFilter{StudentID: "s1"}).Match(r) {
		t.Error("student match")
	}
	if (ReviewFilter{StudentID: "s2"}).Match(r) {
		t.Error("wrong student")
	}
	if !(ReviewFilter{CourseID: "c1"}).Match(r) {
		t.Error("course match")
	}
	if (ReviewFilter{CourseID: "c2"}).Match(r) {
		t.Error("wrong course")
	}
	if !(ReviewFilter{MinRating: 3, MaxRating: 5}).Match(r) {
		t.Error("rating range match")
	}
	if (ReviewFilter{MinRating: 5}).Match(r) {
		t.Error("rating too low")
	}
	if (ReviewFilter{MaxRating: 2}).Match(r) {
		t.Error("rating too high")
	}
}

func TestValidationError(t *testing.T) {
	e := NewValidationError("name", "不能为空")
	if e.Error() != "name: 不能为空" {
		t.Errorf("error = %s", e.Error())
	}
	if !IsValidationError(e) {
		t.Error("should be validation error")
	}
	if IsValidationError(nil) {
		t.Error("nil should not be validation error")
	}
	e2 := NewValidationError("", "general error")
	if e2.Error() != "general error" {
		t.Errorf("error = %s", e2.Error())
	}
}

func TestCourseTransitionsMapCoverage(t *testing.T) {
	if CanTransitionCourse("unknown", CourseStatusPublished) {
		t.Error("unknown from should not transition")
	}
}

func TestEnrollmentTransitionsMapCoverage(t *testing.T) {
	if CanTransitionEnrollment("unknown", EnrollmentStatusActive) {
		t.Error("unknown from should not transition")
	}
}

func TestInstructorFilterWhitespace(t *testing.T) {
	ins := &Instructor{Name: "Alice", Title: "T"}
	if !(InstructorFilter{Keyword: "  "}).Match(ins) {
		t.Error("whitespace-only keyword should match all")
	}
}

func TestStudentFilterWhitespace(t *testing.T) {
	st := &Student{Name: "Tom", Email: "tom@example.com"}
	if !(StudentFilter{Keyword: "  "}).Match(st) {
		t.Error("whitespace-only keyword should match all")
	}
}

func TestCourseFilterWhitespaceKeyword(t *testing.T) {
	c := &Course{Title: "Go"}
	if !(CourseFilter{Keyword: "  "}).Match(c) {
		t.Error("whitespace-only keyword should match all")
	}
}

func TestChapterFilterWhitespaceKeyword(t *testing.T) {
	ch := &Chapter{Title: "Ch1"}
	if !(ChapterFilter{Keyword: "  "}).Match(ch) {
		t.Error("whitespace-only keyword should match all")
	}
}

func TestReviewFilterZeroMinMax(t *testing.T) {
	r := &Review{Rating: 4}
	if !(ReviewFilter{MinRating: 0, MaxRating: 0}).Match(r) {
		t.Error("zero min/max should match all")
	}
}

func TestCourseFilterZeroMinMaxPrice(t *testing.T) {
	c := &Course{Price: 100}
	if !(CourseFilter{MinPrice: 0, MaxPrice: 0}).Match(c) {
		t.Error("zero min/max price should match all")
	}
}

func TestProgressStatusConstants(t *testing.T) {
	if ProgressStatusNotStarted != "not_started" {
		t.Error("constant mismatch")
	}
	if ProgressStatusInProgress != "in_progress" {
		t.Error("constant mismatch")
	}
	if ProgressStatusCompleted != "completed" {
		t.Error("constant mismatch")
	}
}

func TestEnrollmentStatusConstants(t *testing.T) {
	if EnrollmentStatusActive != "active" {
		t.Error("constant mismatch")
	}
	if EnrollmentStatusCompleted != "completed" {
		t.Error("constant mismatch")
	}
	if EnrollmentStatusCancelled != "cancelled" {
		t.Error("constant mismatch")
	}
}

func TestCourseStatusConstants(t *testing.T) {
	if CourseStatusDraft != "draft" {
		t.Error("constant mismatch")
	}
	if CourseStatusPublished != "published" {
		t.Error("constant mismatch")
	}
	if CourseStatusArchived != "archived" {
		t.Error("constant mismatch")
	}
}

func TestInstructorModelFields(t *testing.T) {
	now := time.Now()
	ins := Instructor{ID: "i1", Name: "A", Title: "T", Bio: "B", CreatedAt: now}
	if ins.ID != "i1" || ins.Name != "A" || ins.Title != "T" || ins.Bio != "B" {
		t.Error("field mismatch")
	}
}

func TestStudentModelFields(t *testing.T) {
	now := time.Now()
	st := Student{ID: "s1", Name: "Tom", Email: "tom@example.com", CreatedAt: now}
	if st.ID != "s1" || st.Name != "Tom" || st.Email != "tom@example.com" {
		t.Error("field mismatch")
	}
}

func TestCourseModelFields(t *testing.T) {
	now := time.Now()
	c := Course{ID: "c1", InstructorID: "i1", Title: "Go", Category: "编程", Price: 100, Status: CourseStatusPublished, CreatedAt: now, UpdatedAt: now}
	if c.ID != "c1" || c.InstructorID != "i1" || c.Title != "Go" || c.Price != 100 {
		t.Error("field mismatch")
	}
}

func TestChapterModelFields(t *testing.T) {
	now := time.Now()
	ch := Chapter{ID: "ch1", CourseID: "c1", Title: "Ch1", Seq: 1, DurationSeconds: 60, VideoURL: "http://v", CreatedAt: now}
	if ch.ID != "ch1" || ch.CourseID != "c1" || ch.Seq != 1 || ch.DurationSeconds != 60 || ch.VideoURL != "http://v" {
		t.Error("field mismatch")
	}
}

func TestEnrollmentModelFields(t *testing.T) {
	now := time.Now()
	e := Enrollment{ID: "e1", StudentID: "s1", CourseID: "c1", Status: EnrollmentStatusActive, CreatedAt: now, UpdatedAt: now}
	if e.ID != "e1" || e.StudentID != "s1" || e.CourseID != "c1" {
		t.Error("field mismatch")
	}
}

func TestProgressModelFields(t *testing.T) {
	now := time.Now()
	p := Progress{ID: "p1", EnrollmentID: "e1", ChapterID: "ch1", Status: ProgressStatusCompleted, WatchedSeconds: 60, UpdatedAt: now}
	if p.ID != "p1" || p.EnrollmentID != "e1" || p.WatchedSeconds != 60 {
		t.Error("field mismatch")
	}
}

func TestReviewModelFields(t *testing.T) {
	now := time.Now()
	r := Review{ID: "r1", StudentID: "s1", CourseID: "c1", Rating: 5, Comment: "好", CreatedAt: now}
	if r.ID != "r1" || r.Rating != 5 || r.Comment != "好" {
		t.Error("field mismatch")
	}
}

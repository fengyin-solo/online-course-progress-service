package service

import (
	"testing"

	"onlineedu/internal/model"
)

// 以下用例覆盖跨实体业务流的端到端场景与边界。

// seedInstructorStudentCourse 创建讲师、学生，并返回三个实体的 ID。
func seedInstructorStudentCourse(t *testing.T, s *Service) (instructorID, studentID, courseID string) {
	t.Helper()
	ins, err := s.CreateInstructor(model.Instructor{Name: "王讲师", Title: "高级讲师", Bio: "十年经验"})
	if err != nil {
		t.Fatalf("create instructor: %v", err)
	}
	stu, err := s.CreateStudent(model.Student{Name: "李同学", Email: "li@example.com"})
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	course, err := s.CreateCourse(model.Course{InstructorID: ins.ID, Title: "Go 实战", Category: "编程", Price: 9900})
	if err != nil {
		t.Fatalf("create course: %v", err)
	}
	return ins.ID, stu.ID, course.ID
}

// publishCourse 将课程发布，返回发布后的课程。
func publishCourse(t *testing.T, s *Service, courseID string) *model.Course {
	t.Helper()
	cur, err := s.GetCourse(courseID)
	if err != nil {
		t.Fatalf("get course: %v", err)
	}
	c, err := s.UpdateCourse(courseID, model.Course{Title: cur.Title, Category: cur.Category, Price: cur.Price, Status: model.CourseStatusPublished})
	if err != nil {
		t.Fatalf("publish course: %v", err)
	}
	return c
}

// archiveCourse 将课程归档，返回归档后的课程。
func archiveCourse(t *testing.T, s *Service, courseID string) *model.Course {
	t.Helper()
	cur, err := s.GetCourse(courseID)
	if err != nil {
		t.Fatalf("get course: %v", err)
	}
	c, err := s.UpdateCourse(courseID, model.Course{Title: cur.Title, Category: cur.Category, Price: cur.Price, Status: model.CourseStatusArchived})
	if err != nil {
		t.Fatalf("archive course: %v", err)
	}
	return c
}

func TestFullLearningFlow(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)

	ch1, err := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第一章", Seq: 1, DurationSeconds: 600})
	if err != nil {
		t.Fatalf("create chapter1: %v", err)
	}
	ch2, err := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第二章", Seq: 2, DurationSeconds: 720})
	if err != nil {
		t.Fatalf("create chapter2: %v", err)
	}

	en, err := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID})
	if err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if en.Status != model.EnrollmentStatusActive {
		t.Fatalf("enrollment status = %s, want active", en.Status)
	}

	pr1, err := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch1.ID})
	if err != nil {
		t.Fatalf("create progress ch1: %v", err)
	}
	pr2, err := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch2.ID})
	if err != nil {
		t.Fatalf("create progress ch2: %v", err)
	}

	// 只完成一章，报名仍应处于 active。
	if _, err := s.UpdateProgress(pr1.ID, model.Progress{Status: model.ProgressStatusCompleted, WatchedSeconds: 600}); err != nil {
		t.Fatalf("complete ch1: %v", err)
	}
	got, _ := s.GetEnrollment(en.ID)
	if got.Status != model.EnrollmentStatusActive {
		t.Fatalf("after one chapter, status = %s, want active", got.Status)
	}

	// 完成第二章后自动完成报名。
	if _, err := s.UpdateProgress(pr2.ID, model.Progress{Status: model.ProgressStatusCompleted, WatchedSeconds: 720}); err != nil {
		t.Fatalf("complete ch2: %v", err)
	}
	got, _ = s.GetEnrollment(en.ID)
	if got.Status != model.EnrollmentStatusCompleted {
		t.Fatalf("after all chapters, status = %s, want completed", got.Status)
	}

	// 已完成报名的学生可评价。
	if _, err := s.CreateReview(model.Review{StudentID: studentID, CourseID: courseID, Rating: 5, Comment: "很好"}); err != nil {
		t.Fatalf("create review: %v", err)
	}
}

func TestPartialProgressDoesNotComplete(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)

	ch1, _ := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第一章", Seq: 1})
	ch2, _ := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第二章", Seq: 2})
	ch3, _ := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第三章", Seq: 3})

	en, err := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID})
	if err != nil {
		t.Fatalf("enroll: %v", err)
	}

	p1, _ := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch1.ID, Status: model.ProgressStatusCompleted})
	p2, _ := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch2.ID, Status: model.ProgressStatusCompleted})
	if _, err := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch3.ID, Status: model.ProgressStatusInProgress}); err != nil {
		t.Fatalf("create progress ch3: %v", err)
	}

	// 故意只完成两章（p3 仍 in_progress），确认不会自动完成。
	_ = p1
	_ = p2
	got, _ := s.GetEnrollment(en.ID)
	if got.Status != model.EnrollmentStatusActive {
		t.Fatalf("status = %s, want active", got.Status)
	}
}

func TestProgressWatchedSecondsUpdate(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)
	ch, _ := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第一章", Seq: 1, DurationSeconds: 900})
	en, _ := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID})

	p, err := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch.ID, WatchedSeconds: 100})
	if err != nil {
		t.Fatalf("create progress: %v", err)
	}
	updated, err := s.UpdateProgress(p.ID, model.Progress{WatchedSeconds: 350, Status: model.ProgressStatusInProgress})
	if err != nil {
		t.Fatalf("update progress: %v", err)
	}
	if updated.WatchedSeconds != 350 {
		t.Fatalf("watched = %d, want 350", updated.WatchedSeconds)
	}
	if updated.Status != model.ProgressStatusInProgress {
		t.Fatalf("status = %s, want in_progress", updated.Status)
	}
}

func TestProgressNegativeWatchedIgnored(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)
	ch, _ := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第一章", Seq: 1})
	en, _ := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID})
	p, _ := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch.ID, WatchedSeconds: 200})

	// 负数观看时长不应覆盖原值（服务层约定 >=0 才更新）。
	updated, err := s.UpdateProgress(p.ID, model.Progress{WatchedSeconds: -5})
	if err != nil {
		t.Fatalf("update progress: %v", err)
	}
	if updated.WatchedSeconds != 200 {
		t.Fatalf("watched = %d, want 200 (negative ignored)", updated.WatchedSeconds)
	}
}

func TestCreateProgressDuplicateConflict(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)
	ch, _ := s.CreateChapter(model.Chapter{CourseID: courseID, Title: "第一章", Seq: 1})
	en, _ := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID})

	if _, err := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch.ID}); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := s.CreateProgress(model.Progress{EnrollmentID: en.ID, ChapterID: ch.ID}); err == nil {
		t.Fatal("duplicate progress should conflict")
	}
}

func TestReviewRejectedAfterCancellation(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)
	en, _ := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID})

	// 取消报名后，评价应被拒绝。
	if _, err := s.UpdateEnrollment(en.ID, model.Enrollment{Status: model.EnrollmentStatusCancelled}); err != nil {
		t.Fatalf("cancel enrollment: %v", err)
	}
	if _, err := s.CreateReview(model.Review{StudentID: studentID, CourseID: courseID, Rating: 5}); err == nil {
		t.Fatal("review after cancellation should fail")
	}
}

func TestReviewDuplicateConflict(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID}); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if _, err := s.CreateReview(model.Review{StudentID: studentID, CourseID: courseID, Rating: 4}); err != nil {
		t.Fatalf("first review: %v", err)
	}
	if _, err := s.CreateReview(model.Review{StudentID: studentID, CourseID: courseID, Rating: 5}); err == nil {
		t.Fatal("duplicate review should conflict")
	}
}

func TestEnrollArchivedCourseRejected(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	course := publishCourse(t, s, courseID)
	archiveCourse(t, s, course.ID)
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID}); err == nil {
		t.Fatal("enroll archived course should fail")
	}
}

func TestCancelThenReEnrollStillConflict(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	publishCourse(t, s, courseID)
	en, err := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID})
	if err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if _, err := s.UpdateEnrollment(en.ID, model.Enrollment{Status: model.EnrollmentStatusCancelled}); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	// 取消后同一学生再次报名同一课程仍应冲突（报名记录已存在）。
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID}); err == nil {
		t.Fatal("re-enroll after cancel should conflict")
	}
}

func TestCourseArchiveWithActiveEnrollmentStillAllowed(t *testing.T) {
	s := newTestService()
	_, studentID, courseID := seedInstructorStudentCourse(t, s)
	course := publishCourse(t, s, courseID)
	if _, err := s.CreateEnrollment(model.Enrollment{StudentID: studentID, CourseID: courseID}); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	// 归档课程本身不受报名限制（仅删除课程时受限）。
	archiveCourse(t, s, course.ID)
}

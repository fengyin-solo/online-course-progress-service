// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"onlineedu/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateInstructor(i *model.Instructor) error
	GetInstructor(id string) (*model.Instructor, error)
	ListInstructors() []*model.Instructor
	UpdateInstructor(i *model.Instructor) error
	DeleteInstructor(id string) error

	CreateStudent(s *model.Student) error
	GetStudent(id string) (*model.Student, error)
	ListStudents() []*model.Student
	UpdateStudent(s *model.Student) error
	DeleteStudent(id string) error

	CreateCourse(c *model.Course) error
	GetCourse(id string) (*model.Course, error)
	ListCourses() []*model.Course
	UpdateCourse(c *model.Course) error
	DeleteCourse(id string) error

	CreateChapter(c *model.Chapter) error
	GetChapter(id string) (*model.Chapter, error)
	ListChapters() []*model.Chapter
	UpdateChapter(c *model.Chapter) error
	DeleteChapter(id string) error
	ListChaptersByCourse(courseID string) []*model.Chapter

	CreateEnrollment(e *model.Enrollment) error
	GetEnrollment(id string) (*model.Enrollment, error)
	ListEnrollments() []*model.Enrollment
	UpdateEnrollment(e *model.Enrollment) error
	DeleteEnrollment(id string) error
	GetEnrollmentByStudentCourse(studentID, courseID string) (*model.Enrollment, error)
	ListEnrollmentsByCourse(courseID string) []*model.Enrollment
	ListEnrollmentsByStudent(studentID string) []*model.Enrollment

	CreateProgress(p *model.Progress) error
	GetProgress(id string) (*model.Progress, error)
	ListProgress() []*model.Progress
	UpdateProgress(p *model.Progress) error
	DeleteProgress(id string) error
	GetProgressByEnrollmentChapter(enrollmentID, chapterID string) (*model.Progress, error)
	ListProgressByEnrollment(enrollmentID string) []*model.Progress

	CreateReview(r *model.Review) error
	GetReview(id string) (*model.Review, error)
	ListReviews() []*model.Review
	UpdateReview(r *model.Review) error
	DeleteReview(id string) error
	ListReviewsByCourse(courseID string) []*model.Review
	GetReviewByStudentCourse(studentID, courseID string) (*model.Review, error)
}

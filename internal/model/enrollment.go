package model

import (
	"time"
)

const (
	EnrollmentStatusActive    = "active"
	EnrollmentStatusCompleted = "completed"
	EnrollmentStatusCancelled = "cancelled"
)

var enrollmentTransitions = map[string]map[string]bool{
	EnrollmentStatusActive: {EnrollmentStatusCompleted: true, EnrollmentStatusCancelled: true},
}

func CanTransitionEnrollment(from, to string) bool {
	if from == to {
		return true
	}
	if m, ok := enrollmentTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Enrollment struct {
	ID        string    `json:"id"`
	StudentID string    `json:"student_id"`
	CourseID  string    `json:"course_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (e *Enrollment) Validate() error {
	if e.StudentID == "" {
		return NewValidationError("student_id", "学生 ID 不能为空")
	}
	if e.CourseID == "" {
		return NewValidationError("course_id", "课程 ID 不能为空")
	}
	if e.Status == "" {
		e.Status = EnrollmentStatusActive
	}
	if e.Status != EnrollmentStatusActive && e.Status != EnrollmentStatusCompleted && e.Status != EnrollmentStatusCancelled {
		return NewValidationError("status", "报名状态不合法")
	}
	return nil
}

type EnrollmentFilter struct {
	StudentID string
	CourseID  string
	Status    string
}

func (f EnrollmentFilter) Match(e *Enrollment) bool {
	if f.StudentID != "" && e.StudentID != f.StudentID {
		return false
	}
	if f.CourseID != "" && e.CourseID != f.CourseID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}

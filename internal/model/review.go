package model

import (
	"strings"
	"time"
)

type Review struct {
	ID        string    `json:"id"`
	StudentID string    `json:"student_id"`
	CourseID  string    `json:"course_id"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *Review) Validate() error {
	if r.StudentID == "" {
		return NewValidationError("student_id", "学生 ID 不能为空")
	}
	if r.CourseID == "" {
		return NewValidationError("course_id", "课程 ID 不能为空")
	}
	if r.Rating < 1 || r.Rating > 5 {
		return NewValidationError("rating", "评分必须在 1–5 之间")
	}
	r.Comment = strings.TrimSpace(r.Comment)
	return nil
}

type ReviewFilter struct {
	StudentID string
	CourseID  string
	MinRating int
	MaxRating int
}

func (f ReviewFilter) Match(r *Review) bool {
	if f.StudentID != "" && r.StudentID != f.StudentID {
		return false
	}
	if f.CourseID != "" && r.CourseID != f.CourseID {
		return false
	}
	if f.MinRating > 0 && r.Rating < f.MinRating {
		return false
	}
	if f.MaxRating > 0 && r.Rating > f.MaxRating {
		return false
	}
	return true
}

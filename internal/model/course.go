package model

import (
	"strings"
	"time"
)

const (
	CourseStatusDraft     = "draft"
	CourseStatusPublished = "published"
	CourseStatusArchived  = "archived"
)

var courseTransitions = map[string]map[string]bool{
	CourseStatusDraft:     {CourseStatusPublished: true},
	CourseStatusPublished: {CourseStatusArchived: true},
}

func CanTransitionCourse(from, to string) bool {
	if from == to {
		return true
	}
	if m, ok := courseTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Course struct {
	ID           string    `json:"id"`
	InstructorID string    `json:"instructor_id"`
	Title        string    `json:"title"`
	Category     string    `json:"category"`
	Price        int64     `json:"price"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (c *Course) Validate() error {
	c.Title = strings.TrimSpace(c.Title)
	c.Category = strings.TrimSpace(c.Category)
	if c.Title == "" {
		return NewValidationError("title", "课程标题不能为空")
	}
	if c.Category == "" {
		return NewValidationError("category", "课程分类不能为空")
	}
	if c.Price < 0 {
		return NewValidationError("price", "课程价格不能为负数")
	}
	if c.Status == "" {
		c.Status = CourseStatusDraft
	}
	if c.Status != CourseStatusDraft && c.Status != CourseStatusPublished && c.Status != CourseStatusArchived {
		return NewValidationError("status", "课程状态不合法")
	}
	return nil
}

type CourseFilter struct {
	Category     string
	Status       string
	InstructorID string
	Keyword      string
	MinPrice     int64
	MaxPrice     int64
}

func (f CourseFilter) Match(c *Course) bool {
	if f.Category != "" && c.Category != f.Category {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.InstructorID != "" && c.InstructorID != f.InstructorID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Title), k) {
			return false
		}
	}
	if f.MinPrice > 0 && c.Price < f.MinPrice {
		return false
	}
	if f.MaxPrice > 0 && c.Price < f.MaxPrice {
		return false
	}
	return true
}

package model

import (
	"strings"
	"time"
)

type Instructor struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Title     string    `json:"title"`
	Bio       string    `json:"bio"`
	CreatedAt time.Time `json:"created_at"`
}

func (i *Instructor) Validate() error {
	i.Name = strings.TrimSpace(i.Name)
	i.Title = strings.TrimSpace(i.Title)
	if i.Name == "" {
		return NewValidationError("name", "讲师姓名不能为空")
	}
	if i.Title == "" {
		return NewValidationError("title", "讲师头衔不能为空")
	}
	return nil
}

type InstructorFilter struct {
	Keyword string
}

func (f InstructorFilter) Match(i *Instructor) bool {
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(i.Name), k) &&
			!strings.Contains(strings.ToLower(i.Title), k) {
			return false
		}
	}
	return true
}

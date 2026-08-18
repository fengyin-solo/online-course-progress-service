package model

import (
	"strings"
	"time"
)

type Student struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Student) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	s.Email = strings.TrimSpace(s.Email)
	if s.Name == "" {
		return NewValidationError("name", "学生姓名不能为空")
	}
	if s.Email == "" {
		return NewValidationError("email", "邮箱不能为空")
	}
	if !strings.Contains(s.Email, "@") {
		return NewValidationError("email", "邮箱格式不正确")
	}
	return nil
}

type StudentFilter struct {
	Keyword string
}

func (f StudentFilter) Match(s *Student) bool {
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(s.Name), k) &&
			!strings.Contains(strings.ToLower(s.Email), k) {
			return false
		}
	}
	return true
}

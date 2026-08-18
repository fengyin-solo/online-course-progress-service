package model

import (
	"strings"
	"time"
)

type Chapter struct {
	ID              string    `json:"id"`
	CourseID        string    `json:"course_id"`
	Title           string    `json:"title"`
	Seq             int       `json:"seq"`
	DurationSeconds int       `json:"duration_seconds"`
	VideoURL        string    `json:"video_url"`
	CreatedAt       time.Time `json:"created_at"`
}

func (c *Chapter) Validate() error {
	c.Title = strings.TrimSpace(c.Title)
	c.VideoURL = strings.TrimSpace(c.VideoURL)
	if c.CourseID == "" {
		return NewValidationError("course_id", "所属课程不能为空")
	}
	if c.Title == "" {
		return NewValidationError("title", "章节标题不能为空")
	}
	if c.Seq < 1 {
		return NewValidationError("seq", "章节序号必须大于 0")
	}
	if c.DurationSeconds < 0 {
		return NewValidationError("duration_seconds", "时长不能为负数")
	}
	return nil
}

type ChapterFilter struct {
	CourseID string
	Keyword  string
}

func (f ChapterFilter) Match(c *Chapter) bool {
	if f.CourseID != "" && c.CourseID != f.CourseID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Title), k) {
			return false
		}
	}
	return true
}

package model

import (
	"time"
)

const (
	ProgressStatusNotStarted = "not_started"
	ProgressStatusInProgress = "in_progress"
	ProgressStatusCompleted  = "completed"
)

type Progress struct {
	ID             string    `json:"id"`
	EnrollmentID   string    `json:"enrollment_id"`
	ChapterID      string    `json:"chapter_id"`
	Status         string    `json:"status"`
	WatchedSeconds int       `json:"watched_seconds"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (p *Progress) Validate() error {
	if p.EnrollmentID == "" {
		return NewValidationError("enrollment_id", "报名 ID 不能为空")
	}
	if p.ChapterID == "" {
		return NewValidationError("chapter_id", "章节 ID 不能为空")
	}
	if p.Status == "" {
		p.Status = ProgressStatusNotStarted
	}
	if p.Status != ProgressStatusNotStarted && p.Status != ProgressStatusInProgress && p.Status != ProgressStatusCompleted {
		return NewValidationError("status", "学习状态不合法")
	}
	if p.WatchedSeconds < 0 {
		return NewValidationError("watched_seconds", "观看时长不能为负数")
	}
	return nil
}

type ProgressFilter struct {
	EnrollmentID string
	ChapterID    string
	Status       string
}

func (f ProgressFilter) Match(p *Progress) bool {
	if f.EnrollmentID != "" && p.EnrollmentID != f.EnrollmentID {
		return false
	}
	if f.ChapterID != "" && p.ChapterID != f.ChapterID {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	return true
}

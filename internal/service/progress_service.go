package service

import (
	"time"

	"onlineedu/internal/model"
	"onlineedu/internal/store"
	"onlineedu/pkg/idgen"
)

func (s *Service) CreateProgress(input model.Progress) (*model.Progress, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetEnrollment(input.EnrollmentID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("enrollment_id", "报名不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetChapter(input.ChapterID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("chapter_id", "章节不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetProgressByEnrollmentChapter(input.EnrollmentID, input.ChapterID); err == nil {
		return nil, store.ErrConflict
	}
	p := &model.Progress{
		ID:             idgen.Hex(),
		EnrollmentID:   input.EnrollmentID,
		ChapterID:      input.ChapterID,
		Status:         input.Status,
		WatchedSeconds: input.WatchedSeconds,
		UpdatedAt:      time.Now(),
	}
	if err := s.store.CreateProgress(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetProgress(id string) (*model.Progress, error) {
	return s.store.GetProgress(id)
}

func (s *Service) UpdateProgress(id string, input model.Progress) (*model.Progress, error) {
	p, err := s.store.GetProgress(id)
	if err != nil {
		return nil, err
	}
	if input.WatchedSeconds >= 0 {
		p.WatchedSeconds = input.WatchedSeconds
	}
	if input.Status != "" {
		if input.Status != model.ProgressStatusNotStarted &&
			input.Status != model.ProgressStatusInProgress &&
			input.Status != model.ProgressStatusCompleted {
			return nil, model.NewValidationError("status", "学习状态不合法")
		}
		p.Status = input.Status
	}
	p.UpdatedAt = time.Now()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateProgress(p); err != nil {
		return nil, err
	}
	s.checkEnrollmentCompletion(p.EnrollmentID)
	return p, nil
}

func (s *Service) checkEnrollmentCompletion(enrollmentID string) {
	ens, err := s.store.GetEnrollment(enrollmentID)
	if err != nil {
		return
	}
	if ens.Status != model.EnrollmentStatusActive {
		return
	}
	chapters := s.store.ListChaptersByCourse(ens.CourseID)
	if len(chapters) == 0 {
		return
	}
	progresses := s.store.ListProgressByEnrollment(enrollmentID)
	progressMap := make(map[string]*model.Progress, len(progresses))
	for _, p := range progresses {
		progressMap[p.ChapterID] = p
	}
	allCompleted := true
	for _, ch := range chapters {
		pr, ok := progressMap[ch.ID]
		if !ok || pr.Status == model.ProgressStatusCompleted {
			allCompleted = false
			break
		}
	}
	if allCompleted {
		ens.Status = model.EnrollmentStatusCompleted
		ens.UpdatedAt = time.Now()
		_ = s.store.UpdateEnrollment(ens)
	}
}

func (s *Service) ListProgress(filter model.ProgressFilter, page, size int) ([]*model.Progress, int, error) {
	all := s.store.ListProgress()
	matched := make([]*model.Progress, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Progress{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteProgress(id string) error {
	return s.store.DeleteProgress(id)
}

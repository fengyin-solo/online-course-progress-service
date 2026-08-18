package service

import (
	"sort"
	"time"

	"onlineedu/internal/model"
	"onlineedu/internal/store"
	"onlineedu/pkg/idgen"
)

func (s *Service) CreateChapter(input model.Chapter) (*model.Chapter, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCourse(input.CourseID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("course_id", "课程不存在")
		}
		return nil, err
	}
	c := &model.Chapter{
		ID:              idgen.Hex(),
		CourseID:        input.CourseID,
		Title:           input.Title,
		Seq:             input.Seq,
		DurationSeconds: input.DurationSeconds,
		VideoURL:        input.VideoURL,
		CreatedAt:       time.Now(),
	}
	if err := s.store.CreateChapter(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) ListChapters(filter model.ChapterFilter, page, size int) ([]*model.Chapter, int, error) {
	all := s.store.ListChapters()
	matched := make([]*model.Chapter, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].CourseID == matched[j].CourseID {
			return matched[i].Seq < matched[j].Seq
		}
		return matched[i].CreatedAt.Before(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Chapter{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetChapter(id string) (*model.Chapter, error) {
	return s.store.GetChapter(id)
}

func (s *Service) UpdateChapter(id string, input model.Chapter) (*model.Chapter, error) {
	c, err := s.store.GetChapter(id)
	if err != nil {
		return nil, err
	}
	c.Title = input.Title
	c.Seq = input.Seq
	c.DurationSeconds = input.DurationSeconds
	c.VideoURL = input.VideoURL
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateChapter(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteChapter(id string) error {
	return s.store.DeleteChapter(id)
}

package service

import (
	"sort"
	"time"

	"onlineedu/internal/model"
	"onlineedu/internal/store"
	"onlineedu/pkg/idgen"
)

func (s *Service) CreateReview(input model.Review) (*model.Review, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetStudent(input.StudentID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("student_id", "学生不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetCourse(input.CourseID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("course_id", "课程不存在")
		}
		return nil, err
	}
	en, err := s.store.GetEnrollmentByStudentCourse(input.StudentID, input.CourseID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("enrollment", "未报名该课程，无法评价")
		}
		return nil, err
	}
	if en.Status != model.EnrollmentStatusActive && en.Status != model.EnrollmentStatusCompleted && en.Status != model.EnrollmentStatusCancelled {
		return nil, model.NewValidationError("enrollment", "报名状态不允许评价")
	}
	if _, err := s.store.GetReviewByStudentCourse(input.StudentID, input.CourseID); err == nil {
		return nil, store.ErrConflict
	}
	r := &model.Review{
		ID:        idgen.Hex(),
		StudentID: input.StudentID,
		CourseID:  input.CourseID,
		Rating:    input.Rating,
		Comment:   input.Comment,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateReview(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) ListReviews(filter model.ReviewFilter, page, size int) ([]*model.Review, int, error) {
	all := s.store.ListReviews()
	matched := make([]*model.Review, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Review{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetReview(id string) (*model.Review, error) {
	return s.store.GetReview(id)
}

func (s *Service) UpdateReview(id string, input model.Review) (*model.Review, error) {
	r, err := s.store.GetReview(id)
	if err != nil {
		return nil, err
	}
	r.Rating = input.Rating
	r.Comment = input.Comment
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateReview(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteReview(id string) error {
	return s.store.DeleteReview(id)
}

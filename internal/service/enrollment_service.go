package service

import (
	"sort"
	"time"

	"onlineedu/internal/model"
	"onlineedu/internal/store"
	"onlineedu/pkg/idgen"
)

func (s *Service) CreateEnrollment(input model.Enrollment) (*model.Enrollment, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetStudent(input.StudentID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("student_id", "学生不存在")
		}
		return nil, err
	}
	course, err := s.store.GetCourse(input.CourseID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("course_id", "课程不存在")
		}
		return nil, err
	}
	if course.Status != model.CourseStatusPublished {
		return nil, model.NewValidationError("course_id", "课程未发布，无法报名")
	}
	if _, err := s.store.GetEnrollmentByStudentCourse(input.StudentID, input.CourseID); err == nil {
		return nil, store.ErrConflict
	}
	e := &model.Enrollment{
		ID:        idgen.Hex(),
		StudentID: input.StudentID,
		CourseID:  input.CourseID,
		Status:    model.EnrollmentStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.CreateEnrollment(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) ListEnrollments(filter model.EnrollmentFilter, page, size int) ([]*model.Enrollment, int, error) {
	all := s.store.ListEnrollments()
	matched := make([]*model.Enrollment, 0, len(all))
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
		return []*model.Enrollment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetEnrollment(id string) (*model.Enrollment, error) {
	return s.store.GetEnrollment(id)
}

func (s *Service) UpdateEnrollment(id string, input model.Enrollment) (*model.Enrollment, error) {
	e, err := s.store.GetEnrollment(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && input.Status != e.Status {
		if !model.CanTransitionEnrollment(e.Status, input.Status) {
			return nil, model.NewValidationError("status", "非法的报名状态流转")
		}
		e.Status = input.Status
		e.UpdatedAt = time.Now()
	}
	if err := s.store.UpdateEnrollment(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) DeleteEnrollment(id string) error {
	return s.store.DeleteEnrollment(id)
}

package service

import (
	"sort"
	"time"

	"onlineedu/internal/model"
	"onlineedu/internal/store"
	"onlineedu/pkg/idgen"
)

func (s *Service) CreateCourse(input model.Course) (*model.Course, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetInstructor(input.InstructorID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("instructor_id", "讲师不存在")
		}
		return nil, err
	}
	c := &model.Course{
		ID:           idgen.Hex(),
		InstructorID: input.InstructorID,
		Title:        input.Title,
		Category:     input.Category,
		Price:        input.Price,
		Status:       input.Status,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.store.CreateCourse(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) ListCourses(filter model.CourseFilter, page, size int) ([]*model.Course, int, error) {
	all := s.store.ListCourses()
	matched := make([]*model.Course, 0, len(all))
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
		return []*model.Course{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetCourse(id string) (*model.Course, error) {
	return s.store.GetCourse(id)
}

func (s *Service) UpdateCourse(id string, input model.Course) (*model.Course, error) {
	c, err := s.store.GetCourse(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && input.Status != c.Status {
		if !model.CanTransitionCourse(c.Status, input.Status) {
			return nil, model.NewValidationError("status", "非法的课程状态流转")
		}
		c.Status = input.Status
	}
	c.Title = input.Title
	c.Category = input.Category
	c.Price = input.Price
	c.UpdatedAt = time.Now()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCourse(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCourse(id string) error {
	ens := s.store.ListEnrollmentsByCourse(id)
	for _, e := range ens {
		if e.Status == model.EnrollmentStatusActive {
			return model.NewValidationError("course_id", "课程存在进行中的报名，无法删除")
		}
	}
	return s.store.DeleteCourse(id)
}

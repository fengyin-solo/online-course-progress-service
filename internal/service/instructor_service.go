package service

import (
	"sort"
	"time"

	"onlineedu/internal/model"
	"onlineedu/pkg/idgen"
)

func (s *Service) CreateInstructor(input model.Instructor) (*model.Instructor, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	i := &model.Instructor{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Title:     input.Title,
		Bio:       input.Bio,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateInstructor(i); err != nil {
		return nil, err
	}
	return i, nil
}

func (s *Service) ListInstructors(filter model.InstructorFilter, page, size int) ([]*model.Instructor, int, error) {
	all := s.store.ListInstructors()
	matched := make([]*model.Instructor, 0, len(all))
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
		return []*model.Instructor{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetInstructor(id string) (*model.Instructor, error) {
	return s.store.GetInstructor(id)
}

func (s *Service) UpdateInstructor(id string, input model.Instructor) (*model.Instructor, error) {
	i, err := s.store.GetInstructor(id)
	if err != nil {
		return nil, err
	}
	i.Name = input.Name
	i.Title = input.Title
	i.Bio = input.Bio
	if err := i.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateInstructor(i); err != nil {
		return nil, err
	}
	return i, nil
}

func (s *Service) DeleteInstructor(id string) error {
	return s.store.DeleteInstructor(id)
}

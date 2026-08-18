package service

import (
	"sort"
	"time"

	"onlineedu/internal/model"
	"onlineedu/pkg/idgen"
)

func (s *Service) CreateStudent(input model.Student) (*model.Student, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	st := &model.Student{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Email:     input.Email,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateStudent(st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Service) ListStudents(filter model.StudentFilter, page, size int) ([]*model.Student, int, error) {
	all := s.store.ListStudents()
	matched := make([]*model.Student, 0, len(all))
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
		return []*model.Student{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetStudent(id string) (*model.Student, error) {
	return s.store.GetStudent(id)
}

func (s *Service) UpdateStudent(id string, input model.Student) (*model.Student, error) {
	st, err := s.store.GetStudent(id)
	if err != nil {
		return nil, err
	}
	st.Name = input.Name
	st.Email = input.Email
	if err := st.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateStudent(st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Service) DeleteStudent(id string) error {
	return s.store.DeleteStudent(id)
}

package store

import "onlineedu/internal/model"

func (s *MemoryStore) CreateCourse(c *model.Course) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.courses[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCourse(id string) (*model.Course, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.courses[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCourses() []*model.Course {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Course, 0, len(s.courses))
	for _, v := range s.courses {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateCourse(c *model.Course) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.courses[c.ID]; !ok {
		return ErrNotFound
	}
	s.courses[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCourse(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.courses[id]; !ok {
		return ErrNotFound
	}
	delete(s.courses, id)
	return nil
}

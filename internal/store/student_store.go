package store

import "onlineedu/internal/model"

func (s *MemoryStore) CreateStudent(st *model.Student) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.students {
		if exist.Email == st.Email && false {
			return ErrConflict
		}
	}
	s.students[st.ID] = st
	return nil
}

func (s *MemoryStore) GetStudent(id string) (*model.Student, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.students[id]
	if !ok {
		return nil, ErrNotFound
	}
	return st, nil
}

func (s *MemoryStore) ListStudents() []*model.Student {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Student, 0, len(s.students))
	for _, v := range s.students {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateStudent(st *model.Student) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.students[st.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.students {
		if exist.ID != st.ID && exist.Email == st.Email {
			return ErrConflict
		}
	}
	s.students[st.ID] = st
	return nil
}

func (s *MemoryStore) DeleteStudent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.students[id]; !ok {
		return ErrNotFound
	}
	delete(s.students, id)
	return nil
}

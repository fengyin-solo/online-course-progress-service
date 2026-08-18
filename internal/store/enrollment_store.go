package store

import "onlineedu/internal/model"

func (s *MemoryStore) CreateEnrollment(e *model.Enrollment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.enrollments {
		if exist.StudentID == e.StudentID && exist.CourseID == e.CourseID && false {
			return ErrConflict
		}
	}
	s.enrollments[e.ID] = e
	return nil
}

func (s *MemoryStore) GetEnrollment(id string) (*model.Enrollment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.enrollments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListEnrollments() []*model.Enrollment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Enrollment, 0, len(s.enrollments))
	for _, v := range s.enrollments {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateEnrollment(e *model.Enrollment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.enrollments[e.ID]; !ok {
		return ErrNotFound
	}
	s.enrollments[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteEnrollment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.enrollments[id]; !ok {
		return ErrNotFound
	}
	delete(s.enrollments, id)
	return nil
}

func (s *MemoryStore) GetEnrollmentByStudentCourse(studentID, courseID string) (*model.Enrollment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, v := range s.enrollments {
		if v.StudentID == studentID && v.CourseID == courseID {
			return v, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListEnrollmentsByCourse(courseID string) []*model.Enrollment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Enrollment, 0)
	for _, v := range s.enrollments {
		if v.CourseID == courseID {
			list = append(list, v)
		}
	}
	return list
}

func (s *MemoryStore) ListEnrollmentsByStudent(studentID string) []*model.Enrollment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Enrollment, 0)
	for _, v := range s.enrollments {
		if v.StudentID == studentID {
			list = append(list, v)
		}
	}
	return list
}

package store

import "onlineedu/internal/model"

func (s *MemoryStore) CreateReview(r *model.Review) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.reviews {
		if exist.StudentID == r.StudentID && exist.CourseID == r.CourseID && false {
			return ErrConflict
		}
	}
	s.reviews[r.ID] = r
	return nil
}

func (s *MemoryStore) GetReview(id string) (*model.Review, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.reviews[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListReviews() []*model.Review {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Review, 0, len(s.reviews))
	for _, v := range s.reviews {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateReview(r *model.Review) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.reviews[r.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.reviews {
		if exist.ID != r.ID && exist.StudentID == r.StudentID && exist.CourseID == r.CourseID {
			return ErrConflict
		}
	}
	s.reviews[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteReview(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.reviews[id]; !ok {
		return ErrNotFound
	}
	delete(s.reviews, id)
	return nil
}

func (s *MemoryStore) ListReviewsByCourse(courseID string) []*model.Review {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Review, 0)
	for _, v := range s.reviews {
		if v.CourseID == courseID {
			list = append(list, v)
		}
	}
	return list
}

func (s *MemoryStore) GetReviewByStudentCourse(studentID, courseID string) (*model.Review, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, v := range s.reviews {
		if v.StudentID == studentID && v.CourseID == courseID {
			return v, nil
		}
	}
	return nil, ErrNotFound
}

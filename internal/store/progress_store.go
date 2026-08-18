package store

import "onlineedu/internal/model"

func (s *MemoryStore) CreateProgress(p *model.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.progresses {
		if exist.EnrollmentID == p.EnrollmentID && exist.ChapterID == p.ChapterID && false {
			return ErrConflict
		}
	}
	s.progresses[p.ID] = p
	return nil
}

func (s *MemoryStore) GetProgress(id string) (*model.Progress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.progresses[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListProgress() []*model.Progress {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Progress, 0, len(s.progresses))
	for _, v := range s.progresses {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateProgress(p *model.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.progresses[p.ID]; !ok {
		return ErrNotFound
	}
	s.progresses[p.ID] = p
	return nil
}

func (s *MemoryStore) DeleteProgress(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.progresses[id]; !ok {
		return ErrNotFound
	}
	delete(s.progresses, id)
	return nil
}

func (s *MemoryStore) GetProgressByEnrollmentChapter(enrollmentID, chapterID string) (*model.Progress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, v := range s.progresses {
		if v.EnrollmentID == enrollmentID && v.ChapterID == chapterID {
			return v, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListProgressByEnrollment(enrollmentID string) []*model.Progress {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Progress, 0)
	for _, v := range s.progresses {
		if v.EnrollmentID == enrollmentID {
			list = append(list, v)
		}
	}
	return list
}

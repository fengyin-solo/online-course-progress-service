package store

import "onlineedu/internal/model"

func (s *MemoryStore) CreateChapter(c *model.Chapter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chapters[c.ID] = c
	return nil
}

func (s *MemoryStore) GetChapter(id string) (*model.Chapter, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.chapters[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListChapters() []*model.Chapter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Chapter, 0, len(s.chapters))
	for _, v := range s.chapters {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateChapter(c *model.Chapter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.chapters[c.ID]; !ok {
		return ErrNotFound
	}
	s.chapters[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteChapter(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.chapters[id]; !ok {
		return ErrNotFound
	}
	delete(s.chapters, id)
	return nil
}

func (s *MemoryStore) ListChaptersByCourse(courseID string) []*model.Chapter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Chapter, 0)
	for _, v := range s.chapters {
		if v.CourseID == courseID {
			list = append(list, v)
		}
	}
	return list
}

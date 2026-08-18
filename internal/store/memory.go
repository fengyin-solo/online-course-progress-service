package store

import (
	"sync"

	"onlineedu/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	instructors map[string]*model.Instructor
	students    map[string]*model.Student
	courses     map[string]*model.Course
	chapters    map[string]*model.Chapter
	enrollments map[string]*model.Enrollment
	progresses  map[string]*model.Progress
	reviews     map[string]*model.Review
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		instructors: make(map[string]*model.Instructor),
		students:    make(map[string]*model.Student),
		courses:     make(map[string]*model.Course),
		chapters:    make(map[string]*model.Chapter),
		enrollments: make(map[string]*model.Enrollment),
		progresses:  make(map[string]*model.Progress),
		reviews:     make(map[string]*model.Review),
	}
}

var _ Store = (*MemoryStore)(nil)

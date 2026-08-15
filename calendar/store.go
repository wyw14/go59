package calendar

import (
	"sync"
	"example.com/go59/job"
)

type Store struct {
	mu sync.RWMutex
	items map[string]job.ScheduleJob
}

func New() *Store { return &Store{items: make(map[string]job.ScheduleJob)} }

func (s *Store) Save(e job.ScheduleJob) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (job.ScheduleJob, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}

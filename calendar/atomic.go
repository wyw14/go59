package calendar

import (
	"errors"
	"example.com/go59/job"
)

var ErrNotFound = errors.New("jobschedule item not found")

func (s *Store) Update(id string, fn func(*job.ScheduleJob) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { return err }
	s.items[id] = work.Clone()
	return nil
}

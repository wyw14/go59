package schedule

import (
	"errors"
	"time"
)

type Recurrence struct{ Every time.Duration }

func New(every time.Duration) (Recurrence, error) {
	if every <= 0 {
		return Recurrence{}, errors.New("interval must be positive")
	}
	return Recurrence{Every: every}, nil
}
func (r Recurrence) Next(after time.Time) time.Time { return after.Add(r.Every) }

package job

import "errors"

var ErrInvalid = errors.New("invalid jobschedule value")

func Validate(e ScheduleJob) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority < 0 { return ErrInvalid }
	return nil
}

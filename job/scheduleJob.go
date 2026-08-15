package job

import "time"

type ScheduleJob struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e ScheduleJob) Clone() ScheduleJob {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *ScheduleJob) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}

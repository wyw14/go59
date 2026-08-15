package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go59/job"
	"example.com/go59/runner"
)

func main() {
	v := job.ScheduleJob{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := runner.Process(context.Background(), []job.ScheduleJob{v}, func(got job.ScheduleJob) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}

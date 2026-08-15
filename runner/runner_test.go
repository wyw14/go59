package runner

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
	"example.com/go59/job"
	"example.com/go59/calendar"
)

func TestProcessCancellationAndDeduplication(t *testing.T) {
	ctx,cancel:=context.WithCancel(context.Background()); cancel(); calls:=0
	err:=Process(ctx,[]job.ScheduleJob{{ID:"a",Priority:1}},func(job.ScheduleJob)error{calls++;return nil})
	if !errors.Is(err,context.Canceled)||calls!=0 { t.Fatalf("cancel result err=%v calls=%d",err,calls) }
	calls=0; err=Process(context.Background(),[]job.ScheduleJob{{ID:"a",Priority:1},{ID:"a",Priority:1}},func(job.ScheduleJob)error{calls++;return nil})
	if err!=nil||calls!=1 { t.Fatalf("dedupe err=%v calls=%d",err,calls) }
}

func TestExportTransitionDefaultAndExpiry(t *testing.T) {
	want:=errors.New("encode"); if err:=Export(context.Background(),func()([]byte,error){return nil,want},&bytes.Buffer{}); !errors.Is(err,want){t.Fatalf("lost encoder error: %v",err)}
	v:=job.ScheduleJob{ID:"a",State:"new"}; if err:=Transition(&v,"done"); err==nil||v.State!="new" { t.Fatalf("invalid transition changed state: %#v err=%v",v,err) }
	off:=false; if ResolveEnabled(&off,true) { t.Fatal("explicit false was replaced") }
	s:= calendar.New(); at:=time.Unix(100,0); s.Save(job.ScheduleJob{ID:"a",UpdatedAt:at}); if Expire(s,at)!=0 { t.Fatal("exact cutoff expired") }
}

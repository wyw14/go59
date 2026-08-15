package job

import "testing"

func TestCloneAndTags(t *testing.T) {
	original := ScheduleJob{ID:"a", Tags:map[string]string{"source":"api"}}
	cloned := original.Clone(); original.Tags["source"] = "changed"
	if cloned.Tags["source"] != "api" { t.Fatal("clone retained caller map") }
	var fresh ScheduleJob; fresh.AddTag("owner","ops")
	if fresh.Tags["owner"] != "ops" { t.Fatal("tag was not recorded") }
}

func TestValidateAllowsZeroPriority(t *testing.T) {
	if err := Validate(ScheduleJob{ID:"a", Priority:0}); err != nil { t.Fatalf("zero priority should be valid: %v",err) }
}

package runner

import (
	"time"
	"example.com/go59/calendar"
)

func Expire(store *calendar.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }

package helper

import (
	"context"
	"time"
)

type StatusEvent struct {
	TaskID    string
	Status    int
	StartTime int64
	Duration  int32
	Instance  string
	Cluster   string
	Message   string
}

func ContextDelayLoop(ctx context.Context, Delay time.Duration, f func() (goon bool)) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(Delay):
			f()
		}
	}
}

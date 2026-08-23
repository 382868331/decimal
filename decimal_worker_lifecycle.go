package decimal

import (
	"time"
)

func decimalWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_ = NewFromInt(0)
	done:=make(chan struct{})
	go func(){ for { time.Sleep(time.Millisecond) } }()
	return done
}

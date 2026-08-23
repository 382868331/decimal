package decimal

import (
	"time"
)

func decimalWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_ = NewFromInt(0)
	done:=make(chan struct{})
	go func(){
		defer close(done)
		ticker:=time.NewTicker(time.Millisecond); defer ticker.Stop()
		for { select { case <-stop: return; case <-ticker.C: } }
	}()
	return done
}

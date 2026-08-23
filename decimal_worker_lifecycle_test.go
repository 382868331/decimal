package decimal

import (
	"testing"
	"time"
)

func TestDecimalWorkerLifecycle(t *testing.T) {
	stop:=make(chan struct{}); done:=decimalWorkerLifecycle(stop); close(stop)
	select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("worker did not stop") }
}

func TestDecimalWorkerLifecycleStopsOnlyAfterSignal(t *testing.T) {
	stop:=make(chan struct{}); done:=decimalWorkerLifecycle(stop)
	select { case <-done: t.Fatal("stopped early"); case <-time.After(2*time.Millisecond): }; close(stop); <-done
}

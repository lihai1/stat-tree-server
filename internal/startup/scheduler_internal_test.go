package startup

import (
	"testing"
	"time"
)

func TestRunNowAndEvery(t *testing.T) {
	calls := make(chan struct{}, 10)
	stop := make(chan struct{})
	done := make(chan struct{})

	go func() {
		runNowAndEvery(time.Hour, stop, func() { calls <- struct{}{} })
		close(done)
	}()

	select {
	case <-calls:
	case <-time.After(5 * time.Second):
		t.Fatal("expected a refresh at startup, long before the first tick")
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("expected the scheduler to end when stopped")
	}
	if len(calls) != 0 {
		t.Fatalf("expected one refresh before the first tick, got %d more", len(calls))
	}
}

func TestRunNowAndEvery_RepeatsOnTheInterval(t *testing.T) {
	calls := make(chan struct{})
	stop := make(chan struct{})
	defer close(stop)

	go runNowAndEvery(time.Millisecond, stop, func() {
		select {
		case calls <- struct{}{}:
		case <-stop:
		}
	})

	for i := 0; i < 3; i++ {
		select {
		case <-calls:
		case <-time.After(5 * time.Second):
			t.Fatalf("expected refresh %d", i+1)
		}
	}
}

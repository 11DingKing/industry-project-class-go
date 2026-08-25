package worker

import (
	"testing"
	"time"
)

func TestBackoffGrowth(t *testing.T) {
	if Backoff(1) != time.Second || Backoff(2) != 2*time.Second || Backoff(3) != 4*time.Second {
		t.Fatal("growth")
	}
	if Backoff(0) != time.Second {
		t.Fatal("zero")
	}
	if Backoff(99) != 128*time.Second {
		t.Fatal("cap")
	}
}
func TestRetryable(t *testing.T) {
	if !Retryable(1, 2) || Retryable(2, 2) {
		t.Fatal("retry")
	}
}
func TestNextAttempt(t *testing.T) {
	now := time.Now()
	if !NextAttempt(now, 2).Equal(now.Add(2 * time.Second)) {
		t.Fatal("next")
	}
}

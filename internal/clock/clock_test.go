package clock

import (
	"testing"
	"time"
)

func TestFixedClock(t *testing.T) {
	want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := (Fixed{Value: want}).Now(); !got.Equal(want) {
		t.Fatal(got)
	}
}
func TestSince(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := Fixed{Value: base.Add(5 * time.Minute)}
	if Since(c, base) != 5*time.Minute {
		t.Fatal("duration")
	}
}
func TestExpiredBoundary(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := Fixed{Value: now}
	if !Expired(c, now) {
		t.Fatal("boundary not expired")
	}
	if Expired(Fixed{Value: now.Add(-time.Second)}, now) {
		t.Fatal("early expiry")
	}
}
func TestRealClock(t *testing.T) {
	before := time.Now().UTC()
	got := (Real{}).Now()
	after := time.Now().UTC()
	if got.Before(before) || got.After(after) {
		t.Fatal(got)
	}
}

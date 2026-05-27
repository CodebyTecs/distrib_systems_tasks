package service

import "testing"

func TestSystemClockNowUTC(t *testing.T) {
	clock := NewSystemClock()
	now := clock.NowUTC()
	if now.IsZero() {
		t.Fatalf("expected non-zero time")
	}
}

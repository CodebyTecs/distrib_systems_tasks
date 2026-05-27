package uid

import (
	"testing"
	"time"
)

func TestUUIDGenerationAndValidation(t *testing.T) {
	id, err := NewUUID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !IsValidUUID(id) {
		t.Fatalf("expected valid uuid")
	}
	if IsValidUUID("bad") {
		t.Fatalf("expected invalid uuid")
	}
}

func TestDeterministicSlotUUID(t *testing.T) {
	start := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)
	a := DeterministicSlotUUID("11111111-1111-4111-8111-111111111111", start, end)
	b := DeterministicSlotUUID("11111111-1111-4111-8111-111111111111", start, end)
	if a != b {
		t.Fatalf("expected deterministic uuid")
	}
	if !IsValidUUID(a) {
		t.Fatalf("expected valid deterministic uuid")
	}
}

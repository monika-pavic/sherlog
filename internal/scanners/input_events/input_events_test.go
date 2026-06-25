package input_events

import (
	"testing"
	"time"
)

func TestUpdateLifetimeTracksOpenedAndClosedAt(t *testing.T) {
	t0 := time.Unix(100, 0)
	t1 := time.Unix(160, 0)

	scanner := &EventFileScanner{
		clock: func() time.Time { return t0 },
		life: make(map[string]*EventLifetime),
	}

	first := scanner.updateLifetime(map[int][]string{
		1234: []string{"/dev/input/event3"},
	})
	if len(first) != 1 {
		t.Fatalf("expected 1 lifetime after first observation, got %d", len(first))
	}
	if first[0].OpenedAt != t0 {
		t.Fatalf("expected openedAt %v, got %v", t0, first[0].OpenedAt)
	}
	if first[0].ClosedAt != nil {
		t.Fatalf("expected closedAt to be nil while active")
	}
	if !first[0].Active {
		t.Fatalf("expected lifetime to be active after first observation")
	}

	scanner.clock = func() time.Time { return t1 }
	second := scanner.updateLifetime(map[int][]string{})
	if len(second) != 0 {
		t.Fatalf("expected no active observations after close, got %d", len(second))
	}

	timeline := scanner.Timeline()
	if len(timeline) != 1 {
		t.Fatalf("expected 1 timeline entry, got %d", len(timeline))
	}
	if timeline[0].ClosedAt == nil {
		t.Fatalf("expected closedAt to be set after disappearance")
	}
	if !timeline[0].ClosedAt.Equal(t1) {
		t.Fatalf("expected closedAt %v, got %v", t1, timeline[0].ClosedAt)
	}
	if timeline[0].Active {
		t.Fatalf("expected lifetime to be inactive after close")
	}
}

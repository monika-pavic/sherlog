package check

import (
	"testing"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

func TestLongTimeInputEventCheck(t *testing.T) {
	t.Run("returns true after threshold", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			OpenedAt: time.Now().Add(-31 * time.Minute),
		}

		if !LongTimeInputEventCheck(candidate) {
			t.Fatalf("expected long-lived input event to be suspicious")
		}
	})

	t.Run("returns false for fresh observations", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			OpenedAt: time.Now().Add(-10 * time.Minute),
		}

		if LongTimeInputEventCheck(candidate) {
			t.Fatalf("expected fresh input event to be ignored")
		}
	})

	t.Run("returns false for non-input candidates", func(t *testing.T) {
		candidate := &candidates.GraphicalCandidate{PID: 1}

		if LongTimeInputEventCheck(candidate) {
			t.Fatalf("expected non-input candidate to be ignored")
		}
	})

	t.Run("returns false for closed handles", func(t *testing.T) {
		closedAt := time.Now().Add(-1 * time.Minute)
		candidate := &candidates.InputEventCandidate{
			OpenedAt: time.Now().Add(-50 * time.Minute),
			ClosedAt: &closedAt,
		}

		if LongTimeInputEventCheck(candidate) {
			t.Fatalf("expected closed input event to be ignored")
		}
	})
}

func TestShortTimeInputEventCheck(t *testing.T) {
	t.Run("returns true for very fresh active observations", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			OpenedAt: time.Now().Add(-5 * time.Second),
		}

		if !ShortTimeInputEventCheck(candidate) {
			t.Fatalf("expected very short active input event to match")
		}
	})

	t.Run("returns false after short threshold", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			OpenedAt: time.Now().Add(-2 * time.Minute),
		}

		if ShortTimeInputEventCheck(candidate) {
			t.Fatalf("expected old input event to not match short-lived check")
		}
	})

	t.Run("returns false for closed observations", func(t *testing.T) {
		closedAt := time.Now()
		candidate := &candidates.InputEventCandidate{
			OpenedAt: time.Now().Add(-5 * time.Second),
			ClosedAt: &closedAt,
		}

		if ShortTimeInputEventCheck(candidate) {
			t.Fatalf("expected closed input event to not match short-lived check")
		}
	})
}

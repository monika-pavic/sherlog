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
}
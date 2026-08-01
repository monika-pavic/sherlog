package input_events

import (
	"testing"
)

func TestGenerateInputEventChecker(t *testing.T) {
	checker, err := generateInputEventChecker(map[string]struct{}{"/dev/input/event3": {}})
	if err != nil {
		t.Fatalf("expected checker to be created, got error: %v", err)
	}

	if !checker("/dev/input/event3") {
		t.Fatalf("expected relevant event path to be accepted")
	}
	if checker("/dev/input/event4") {
		t.Fatalf("expected irrelevant event path to be rejected")
	}
}

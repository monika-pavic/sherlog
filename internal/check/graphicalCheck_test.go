package check

import (
	"testing"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/xorg"
)

func TestGraphicalActiveWindowCheck(t *testing.T) {
	originalActiveWindows := xorg.ActiveWindows
	t.Cleanup(func() {
		xorg.ActiveWindows = originalActiveWindows
	})

	t.Run("returns true when candidate pid is not in active windows", func(t *testing.T) {
		xorg.ActiveWindows = []int{101, 202, 303}
		graphicalCandidate := &candidates.GraphicalCandidate{PID: 404}

		if !GraphicalActiveWindowCheck(graphicalCandidate) {
			t.Fatal("expected graphical check to return true for a pid that is not in the active window list")
		}
	})

	t.Run("returns false when candidate pid is in active windows", func(t *testing.T) {
		xorg.ActiveWindows = []int{101, 202, 303}
		graphicalCandidate := &candidates.GraphicalCandidate{PID: 202}

		if GraphicalActiveWindowCheck(graphicalCandidate) {
			t.Fatal("expected graphical check to return false for a pid that is in the active window list")
		}
	})
}

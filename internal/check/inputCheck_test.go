package check

import (
	"testing"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
)

func TestNetworkCheck(t *testing.T) {

	candidate := &candidates.InputEventCandidate{
		PID: 1234,
		NetworkInfo: network.NetworkInformation{
			NetworkConnections: []network.NetworkConnection{{}, {}},
		},
	}

	t.Run("returns true when candidate has network connections", func(t *testing.T) {
		if !NetworkCheck(candidate) {
			t.Fatal("expected network check to return true for a candidate with network connections")
		}
	})

	t.Run("returns false when candidate has no network connections", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{PID: 1234}

		if NetworkCheck(candidate) {
			t.Fatal("expected network check to return false for a candidate with no network connections")
		}
	})
}

func TestWriteAccessCheck(t *testing.T) {
	t.Run("returns true when candidate has a writable file", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			PID: 1234,
			OpenFile: files.FileInformation{
				OpenFiles: []files.OpenFile{{Path: "/tmp/test", Access: "write"}},
			},
		}

		if !WriteAccessCheck(candidate) {
			t.Fatal("expected write access check to return true for a candidate with a writable file")
		}
	})

	t.Run("returns false when candidate has no writable files", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			PID: 1234,
			OpenFile: files.FileInformation{
				OpenFiles: []files.OpenFile{{Path: "/tmp/test", Access: "read"}},
			},
		}

		if WriteAccessCheck(candidate) {
			t.Fatal("expected write access check to return false for a candidate without writable files")
		}
	})
}

func TestLongTimeInputEventCheck(t *testing.T) {
	candidate := &candidates.InputEventCandidate{
		PID:      1234,
		OpenedAt: time.Now().Add(-30 * time.Minute), // Opened 30 minutes ago
	}

	t.Run("returns true for a long active input event", func(t *testing.T) {
		if !LongTimeInputEventCheck(candidate) {
			t.Fatal("expected long time input event check to return true for a long active input event")
		}
	})

	t.Run("returns false for a short active input event", func(t *testing.T) {
		candidate.OpenedAt = time.Now().Add(-10 * time.Minute) // Opened 10 minutes ago

		if LongTimeInputEventCheck(candidate) {
			t.Fatal("expected long time input event check to return false for a short active input event")
		}
	})
}

func TestShortTimeInputEventCheck(t *testing.T) {
	candidate := &candidates.InputEventCandidate{
		PID:      1234,
		OpenedAt: time.Now().Add(-100 * time.Millisecond), // very recent event
	}

	t.Run("returns true for a short active input event", func(t *testing.T) {
		if !ShortTimeInputEventCheck(candidate) {
			t.Fatal("expected short time input event check to return true for a short active input event")
		}
	})

	t.Run("returns false for a long active input event", func(t *testing.T) {
		candidate.OpenedAt = time.Now().Add(-5 * time.Second) // older than the short threshold

		if ShortTimeInputEventCheck(candidate) {
			t.Fatal("expected short time input event check to return false for a long active input event")
		}
	})
}

func TestUnknownBinaryCheck(t *testing.T) {
	knownBinaryPaths := []string{"/usr/bin/known", "/usr/local/bin/known"}

	t.Run("returns true for an unknown binary path", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			PID: 1234,
			OpenFile: files.FileInformation{
				OpenFiles: []files.OpenFile{{Path: "/tmp/unknown", Access: "write"}},
			},
		}

		if !UnknownBinaryCheck(candidate, knownBinaryPaths) {
			t.Fatal("expected unknown binary check to return true for an unknown binary path")
		}
	})

	t.Run("returns false for a known binary path", func(t *testing.T) {
		candidate := &candidates.InputEventCandidate{
			PID: 1234,
			OpenFile: files.FileInformation{
				OpenFiles: []files.OpenFile{{Path: "/usr/bin/known", Access: "write"}},
			},
		}

		if UnknownBinaryCheck(candidate, knownBinaryPaths) {
			t.Fatal("expected unknown binary check to return false for a known binary path")
		}
	})
}

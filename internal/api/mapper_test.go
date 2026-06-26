package api

import (
	"testing"
)

func TestCalculateScoreCountsWriteAccessAndNetwork(t *testing.T) {
	pc := &ProcessCandidate{
		DevInput: &DevInputEvidence{
			NetworkConnections: []NetworkConnection{{PID: 1}},
			OpenFiles: []OpenFile{{Path: "/tmp/x", Inode: 1, Access: "write"}},
		},
	}

	got := calculateScore(pc)
	if got != 50 {
		t.Fatalf("expected score 50, got %d", got)
	}
}
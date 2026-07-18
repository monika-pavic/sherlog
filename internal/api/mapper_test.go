package api

import (
	"testing"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
	shareddetectionSignals "gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/detectionSignals"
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

func TestLoggerDemoSignalsDetectKeysLog(t *testing.T) {
	pc := &candidates.InputEventCandidate{
		PID: 1,
		ProcessInfo: psinfo.ProcessInfo{
			Name:    "logger-demo",
			Cmd:     "/home/monika/sherlog/mvp/DEMO/logger-demo/main --watch",
			BinPath: "/home/monika/sherlog/mvp/DEMO/logger-demo/main",
		},
	}

	signals := shareddetectionSignals.ForCandidate(pc)
	if len(signals) == 0 {
		t.Fatalf("expected keylogger threat signals, got none")
	}

	var demoFound bool
	for _, finding := range signals {
		if finding.Name == "Keylogger threat" {
			demoFound = true
			break
		}
	}
	if !demoFound {
		t.Fatalf("expected keylogger threat finding")
	}
}
package detectionSignals

import (
	"testing"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
)

func TestForCandidateBuildsDemoLoggerSignals(t *testing.T) {
	candidate := &candidates.InputEventCandidate{
		PID: 42,
		ProcessInfo: psinfo.ProcessInfo{
			Name:    "logger-demo",
			Cmd:     "/home/monika/sherlog/mvp/DEMO/logger-demo/main --watch",
			BinPath: "/home/monika/sherlog/mvp/DEMO/logger-demo/main",
		},
		NetworkInfo: network.NetworkInformation{},
		OpenFile: files.FileInformation{
			OpenFiles: []files.OpenFile{
				{Path: "/tmp/keys.log", Access: "write"},
			},
		},
		OpenedAt: time.Now().Add(-31 * time.Minute),
	}

	findings := ForCandidate(candidate)
	if len(findings) == 0 {
		t.Fatalf("expected findings, got none")
	}

	var demoFound bool
	for _, finding := range findings {
		if finding.Name == "Keylogger threat" {
			demoFound = true
			break
		}
	}
	if !demoFound {
		t.Fatalf("expected keylogger threat finding")
	}
}

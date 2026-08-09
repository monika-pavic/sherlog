package core

import (
	"testing"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
)

func TestScoreCandidate_IncreasesSuspicionForInputSignals(t *testing.T) {
	candidate := &candidates.InputEventCandidate{
		ProcessInfo: psinfo.ProcessInfo{BinPath: "/tmp/unknown-binary"},
		OpenFile: files.FileInformation{OpenFiles: []files.OpenFile{{
			Path:   "/tmp/secret.txt",
			Access: "write",
		}}},
		EventFiles: []string{"/dev/input/event0"},
	}

	score := scoreCandidate(candidate, []string{"/usr/bin/true"})
	if score < 30 {
		t.Fatalf("expected a higher suspicion score for input-related signals, got %d", score)
	}
}

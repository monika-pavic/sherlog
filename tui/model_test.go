package tui

// Prüft die vollständige Fundanzeige und die Sortierung nach Risiko.

import (
	"strings"
	"testing"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

func TestCriticalWarningShowsAllPaths(t *testing.T) {
	paths := []string{
		"/tmp/path-1",
		"/tmp/path-2",
		"/tmp/path-3",
		"/tmp/path-4",
		"/tmp/path-5",
		"/tmp/path-6",
		"/tmp/path-7",
		"/tmp/path-8",
		"/tmp/path-9",
	}

	lines := appendAllWarningSections(nil, []warningSection{{label: "Open Files", paths: paths}}, 80)
	output := strings.Join(lines, "\n")

	for _, path := range paths {
		if !strings.Contains(output, path) {
			t.Errorf("warning output does not contain %q", path)
		}
	}
	if strings.Contains(output, "more") {
		t.Fatalf("warning output contains a truncation marker: %q", output)
	}
}

func TestSortedCandidatesByRisk(t *testing.T) {
	candidates := []api.ProcessCandidate{
		{Score: 40, Process: api.GeneralProcessInfo{PID: 1012}},
		{Score: 90, Process: api.GeneralProcessInfo{PID: 2013}},
		{Score: 90, Process: api.GeneralProcessInfo{PID: 1018}},
		{Score: 10, Process: api.GeneralProcessInfo{PID: 4040}},
	}

	sorted := sortedCandidatesByRisk(candidates)

	gotPIDs := []int{
		sorted[0].Process.PID,
		sorted[1].Process.PID,
		sorted[2].Process.PID,
		sorted[3].Process.PID,
	}
	wantPIDs := []int{1018, 2013, 1012, 4040}
	for i := range wantPIDs {
		if gotPIDs[i] != wantPIDs[i] {
			t.Fatalf("sorted pids = %v, want %v", gotPIDs, wantPIDs)
		}
	}

	if candidates[0].Process.PID != 1012 { // check that the input slice was not mutated
		t.Fatal("sortedCandidatesByRisk mutated input")
	}
}

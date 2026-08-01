package detectionSignals

import (
	"fmt"
	"strings"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/check"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
)

var keyloggerDemoNeedles = []string{"logger-demo", "mvp/logger", "mvp/demo/logger"}

type Finding struct {
	Name     string   `json:"name"`
	Severity string   `json:"severity"`
	Target   string   `json:"target"`
	Evidence []string `json:"evidence,omitempty"`
}

func ForCandidate(candidate candidates.ICandidate) []Finding {
	if candidate == nil {
		return nil
	}

	findings := make([]Finding, 0, 6)
	process := candidate.GetProcessInformation()
	networkInfo := candidate.GetNetworkInformation()
	openFileInfo := candidate.GetOpenFileInformation()

	if len(networkInfo.NetworkConnections) > 0 {
		findings = append(findings, Finding{
			Name:     "Network access",
			Severity: "info",
			Target:   "egress / remote connections",
			Evidence: networkEvidence(networkInfo.NetworkConnections),
		})
	}

	writeFiles := writeAccessEvidence(openFileInfo.OpenFiles)
	if len(writeFiles) > 0 {
		findings = append(findings, Finding{
			Name:     "Write access",
			Severity: "warn",
			Target:   "filesystem",
			Evidence: writeFiles,
		})
	}

	if check.LongTimeInputEventCheck(candidate) {
		findings = append(findings, Finding{
			Name:     "Long-lived input access",
			Severity: "warn",
			Target:   "/dev/input/event*",
			Evidence: []string{openedAtEvidence(candidate)},
		})
	}

	if check.ShortTimeInputEventCheck(candidate) {
		findings = append(findings, Finding{
			Name:     "Fresh input access",
			Severity: "info",
			Target:   "/dev/input/event*",
			Evidence: []string{activeLifetimeEvidence(candidate)},
		})
	}

	if demoEvidence := keyloggerEvidence(process.Name, process.Cmd, process.BinPath, writeFiles); len(demoEvidence) > 0 {
		findings = append(findings, Finding{
			Name:     "Keylogger threat",
			Severity: "warn",
			Target:   "keyboard input + file write activity",
			Evidence: demoEvidence,
		})
	}

	if candidate.GetType() == candidates.Kernel {
		findings = append(findings, Finding{
			Name:     "Kernel evidence",
			Severity: "critical",
			Target:   "kernel module / hook",
			Evidence: []string{"active kernel candidate"},
		})
	}

	if candidate.GetType() == candidates.Graphical && len(networkInfo.NetworkConnections) > 0 {
		findings = append(findings, Finding{
			Name:     "Graphical process network access",
			Severity: "info",
			Target:   "UI process with network activity",
			Evidence: networkEvidence(networkInfo.NetworkConnections),
		})
	}

	return findings
}

func networkEvidence(connections []network.NetworkConnection) []string {
	paths := make([]string, 0, len(connections))
	for _, conn := range connections {
		paths = append(paths, fmt.Sprintf(
			"%s %s -> %s %s %s inode:%d",
			fallback(conn.Protocol, "unknown"),
			fallback(conn.LocalAddr, "no local"),
			fallback(conn.RemoteAddr, "no remote"),
			fallback(conn.RemoteDNS, "unknown"),
			fallback(conn.State, "unknown"),
			conn.Inode,
		))
	}
	return paths
}

func writeAccessEvidence(openFiles []files.OpenFile) []string {
	paths := make([]string, 0, len(openFiles))
	for _, file := range openFiles {
		if strings.TrimSpace(file.Path) == "" {
			continue
		}
		if strings.TrimSpace(file.Access) == "" || strings.EqualFold(file.Access, "write") {
			paths = append(paths, file.Path)
		}
	}
	return paths
}

func openedAtEvidence(candidate candidates.ICandidate) string {
	openedAt, reference, hasCandidateLifetime := candidateLifetime(candidate)
	if !hasCandidateLifetime {
		return "opened-at not available"
	}
	return fmt.Sprintf("opened at %s (age: %s)", openedAt.Format(time.RFC3339), reference.Sub(openedAt).Round(time.Second))
}

func activeLifetimeEvidence(candidate candidates.ICandidate) string {
	openedAt, reference, hasCandidateLifetime := candidateLifetime(candidate)
	if !hasCandidateLifetime {
		return "active lifetime not available"
	}
	return fmt.Sprintf("opened at %s (active for: %s)", openedAt.Format(time.RFC3339), reference.Sub(openedAt).Round(time.Second))
}

func keyloggerEvidence(name, cmdline, binPath string, writeFiles []string) []string {
	matched := make([]string, 0, 4)
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		for _, existing := range matched {
			if existing == value {
				return
			}
		}
		matched = append(matched, value)
	}

	if containsAnyFold(name, keyloggerDemoNeedles...) {
		add("process name: " + name)
	}
	if containsAnyFold(cmdline, keyloggerDemoNeedles...) {
		add("command line: " + cmdline)
	}
	if containsAnyFold(binPath, keyloggerDemoNeedles...) {
		add("binary path: " + binPath)
	}
	for _, file := range writeFiles {
		if containsAnyFold(file, "keys.log") {
			add(file)
		}
	}

	return matched
}

func containsAnyFold(value string, needles ...string) bool {
	value = strings.ToLower(value)
	for _, needle := range needles {
		if strings.Contains(value, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func fallback(value string, empty string) string {
	if strings.TrimSpace(value) == "" {
		return empty
	}
	return value
}

func candidateLifetime(candidate candidates.ICandidate) (time.Time, time.Time, bool) {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() {
		return time.Time{}, time.Time{}, false
	}

	reference := time.Now()
	if inputCandidate.ClosedAt != nil {
		reference = *inputCandidate.ClosedAt
	}
	if reference.Before(inputCandidate.OpenedAt) {
		return time.Time{}, time.Time{}, false
	}

	return inputCandidate.OpenedAt, reference, true
}

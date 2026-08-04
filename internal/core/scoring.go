package core

import (
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/check"
)

func scoreCandidate(candidate candidates.ICandidate, knownBinaryPaths []string) int {
	if candidate == nil {
		return 0
	}

	score := 0

	// High-priority privilege context: unknown binary + input + write + network
	if privilegeContextCheck(candidate, knownBinaryPaths) {
		score += 80
	}

	if inputNetworkActivityCheck(candidate) {
		score += 20
	}

	if candidate.GetType() == candidates.Graphical {
		if check.GraphicalNetworkActivityCheck(candidate) {
			score += 10
		}
		if check.GraphicalWriteAccessCheck(candidate) {
			score += 30
		}
		if graphicalCombinationCheck(candidate) {
			score += 40
		}
	} else {
		if check.NetworkCheck(candidate) {
			score += 10
		}
		if check.WriteAccessCheck(candidate) {
			score += 30
		}
	}
	if check.UnknownBinaryCheck(candidate, knownBinaryPaths) {
		score += 10
	}
	if check.BurstWriteAfterInputStartCheck(candidate) {
		score += 40
	}
	if check.LongTimeInputEventCheck(candidate) {
		score += 50
	}
	if check.ShortTimeInputEventCheck(candidate) {
		score += 20
	}

	return score
}

func collectKnownBinaryPaths(candidateList []candidates.ICandidate) []string {
	knownBinaryPaths := make([]string, 0, len(candidateList))
	seen := make(map[string]struct{}, len(candidateList))

	for _, candidate := range candidateList {
		if candidate == nil {
			continue
		}
		path := strings.TrimSpace(candidate.GetProcessInformation().BinPath)
		if path == "" {
			continue
		}
		normalizedPath := strings.ToLower(path)
		if _, exists := seen[normalizedPath]; exists {
			continue
		}
		seen[normalizedPath] = struct{}{}
		knownBinaryPaths = append(knownBinaryPaths, normalizedPath)
	}

	return knownBinaryPaths
}

func graphicalCombinationCheck(candidate candidates.ICandidate) bool {
	graphicalCandidate, ok := candidate.(*candidates.GraphicalCandidate)
	if !ok || graphicalCandidate.X11SocketPath == "" {
		return false
	}

	return check.GraphicalNetworkActivityCheck(candidate) && check.GraphicalWriteAccessCheck(candidate)
}

func privilegeContextCheck(candidate candidates.ICandidate, knownBinaryPaths []string) bool {
	if candidate == nil {
		return false
	}

	if !check.UnknownBinaryCheck(candidate, knownBinaryPaths) {
		return false
	}

	if candidate.GetType() != candidates.Input {
		return false
	}

	if !check.WriteAccessCheck(candidate) {
		return false
	}

	if !check.NetworkCheck(candidate) {
		return false
	}

	return true
}
 func inputNetworkActivityCheck(candidate candidates.ICandidate) bool {
	if candidate == nil || candidate.GetType() != candidates.Input {
		return false
	}

	if !check.NetworkCheck(candidate) {
		return false
	}

	if candidate.GetType() != candidates.Input {	
		return false
	}
	
	return true
}

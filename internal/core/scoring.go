package core

import (
	"fmt"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/check"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

func scoreCandidate(candidate candidates.ICandidate, knownBinaryPaths []string) int {
	if candidate == nil {
		return 0
	}

	return capScore(scoreBaseSignals(candidate, knownBinaryPaths) + scoreTypeSpecificSignals(candidate, knownBinaryPaths))
}

func scoreBaseSignals(candidate candidates.ICandidate, knownBinaryPaths []string) int {
	score := 0

	if check.UnknownBinaryCheck(candidate, knownBinaryPaths) {
		score += 20
	}

	return score
}

func scoreTypeSpecificSignals(candidate candidates.ICandidate, knownBinaryPaths []string) int {
	if isGraphicalCandidate(candidate) {
		graphicalCandidate, isGraphicalEventCandidate := candidate.(*candidates.GraphicalCandidate)
		if !isGraphicalEventCandidate {
			logger.AppLogger.Warn("[ANALYZER]Casting of graphical candidate failed somehow?!")
			return 0
		}
		return scoreGraphicalSignals(graphicalCandidate)
	}

	if isInputCandidate(candidate) {
		inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
		if !isInputEventCandidate {
			logger.AppLogger.Warn("[ANALYZER]Casting of kernel candidate failed somehow?!")
			return 0
		}
		return scoreInputSignals(inputCandidate, knownBinaryPaths)
	}

	if isKernelCandidate(candidate) {
		kernelCandidate, isKernelEventCandidate := candidate.(*candidates.KernelCandidate)
		if !isKernelEventCandidate {
			logger.AppLogger.Warn("[ANALYZER]Casting of kernel candidate failed somehow?!")
			return 0
		}
		return scoreKernelSignals(kernelCandidate)
	}

	return 0
}

func scoreGraphicalSignals(candidate candidates.ICandidate) int {
	score := scoreNetworkAndWriteAccess(candidate)

	if graphicalCandidate, isGraphicalCandidate := candidate.(*candidates.GraphicalCandidate); isGraphicalCandidate {
		if strings.TrimSpace(graphicalCandidate.X11SocketPath) != "" {
			score += 15
		}
		if len(graphicalCandidate.OpenFile.OpenFiles) > 0 {
			score += 10
		}
	}

	if check.GraphicalActiveWindowCheck(candidate) {
		score += 20
	}

	return score
}

func scoreInputSignals(candidate candidates.ICandidate, knownBinaryPaths []string) int {
	score := scoreNetworkAndWriteAccess(candidate)

	if inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate); isInputEventCandidate {
		if len(inputCandidate.EventFiles) > 0 {
			score += 10
			if len(inputCandidate.EventFiles) > 1 {
				score += 8
			}
		}
	}

	if check.WriteAccessWithNetworkCheck(candidate) {
		score += 15
	}

	if check.PrivilegeContextCheck(candidate, knownBinaryPaths) {
		score += 24
	}

	if check.LongTimeInputEventCheck(candidate) {
		score += 12
	}

	if check.LongActiveInputAccessCheck(candidate) {
		score += 30
	}

	if check.ShortTimeInputEventCheck(candidate) {
		score += 10
	}

	if check.LongActiveInputAccessCheck(candidate) {
		score += 25
	}

	if check.ShortTimeInputEventCheck(candidate) {
		score += 10
	}

	return score
}

func scoreKernelSignals(kernelCandidate *candidates.KernelCandidate) int {
	score := 0

	if check.OutsideLibModuleCheck(kernelCandidate) {
		return 90
	}

	if check.NoLicenceCheck(kernelCandidate) {
		score += 40
	}

	if check.NoRefrencesCheck(kernelCandidate) {
		score += 40
	}

	return score
}

func scoreNetworkAndWriteAccess(candidate candidates.ICandidate) int {
	score := 0

	if check.NetworkCheck(candidate) {
		score += 8
	}

	if check.WriteAccessCheck(candidate) {
		score += 12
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

func isInputCandidate(candidate candidates.ICandidate) bool {
	_, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	return isInputEventCandidate
}

func isGraphicalCandidate(candidate candidates.ICandidate) bool {
	_, isGraphicalCandidate := candidate.(*candidates.GraphicalCandidate)
	return isGraphicalCandidate
}

func isKernelCandidate(candidate candidates.ICandidate) bool {
	_, isKernelCandidate := candidate.(*candidates.KernelCandidate)
	return isKernelCandidate
}

func WriteAccessWithNetworkCheck(candidate candidates.ICandidate) bool {
	return check.WriteAccessCheck(candidate) && check.NetworkCheck(candidate)
}

func capScore(score int) int {
	if score > 100 {
		logger.AppLogger.Warn(fmt.Sprintf("Score of %d was capped to 100!", score))
		return 100
	}

	if score < 0 {
		return 0
	}

	return score
}

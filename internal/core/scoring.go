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
		score += 10
	}

	return score
}

func scoreTypeSpecificSignals(candidate candidates.ICandidate, knownBinaryPaths []string) int {
	if isGraphicalCandidate(candidate) {
		return scoreGraphicalSignals(candidate)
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
	score := 0

	score += scoreNetworkAndWriteAccess(candidate)

	if check.GraphicalActiveWindowCheck(candidate) {
		score += 20
	}

	return score
}

func scoreInputSignals(inputCandidate *candidates.InputEventCandidate, knownBinaryPaths []string) int {
	score := 0

	score += scoreNetworkAndWriteAccess(inputCandidate)

	if check.UnknownBinaryCheck(inputCandidate, knownBinaryPaths) {
		score += 40
	}

	if check.LongTimeInputEventCheck(inputCandidate) {
		score += 10
	}

	if check.BurstWriteAfterInputStartCheck(inputCandidate) {
		score += 20
	}

	if check.LongActiveInputAccessCheck(inputCandidate) {
		score += 25
	}

	if check.ShortTimeInputEventCheck(inputCandidate) {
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
		score += 10
	}

	if check.WriteAccessCheck(candidate) {
		score += 30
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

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

	if check.WriteAccessWithNetworkCheck(candidate) {
		score += 15
	}

	if check.PrivilegeContextCheck(candidate, knownBinaryPaths) {
		score += 24
	}

	return score
}

func scoreTypeSpecificSignals(candidate candidates.ICandidate, knownBinaryPaths []string) int {
	graphicalCandidate := tryCastGraphicalCandidate(candidate)
	if graphicalCandidate != nil {
		return scoreGraphicalSignals(graphicalCandidate)
	}

	inputCandidate := tryCastInputCandidate(candidate)
	if inputCandidate != nil {
		return scoreInputSignals(inputCandidate, knownBinaryPaths)
	}

	kernelCandidate := tryCastKernelCandidate(candidate)
	if kernelCandidate != nil {
		return scoreKernelSignals(kernelCandidate)
	}
	logger.AppLogger.Warn("[ANALYZER] no ICandidate casting successful")
	return 0
}

func scoreGraphicalSignals(graphicalCandidate *candidates.GraphicalCandidate) int {
	score := 0

	if check.GraphicalX11SocketCheck(graphicalCandidate) {
		score += 15
	}
	if check.GraphicalOpenFilesCheck(graphicalCandidate) {
		score += 10
	}

	if check.GraphicalActiveWindowCheck(graphicalCandidate) {
		score += 20
	}

	return score
}

func scoreInputSignals(inputCandidate *candidates.InputEventCandidate, knownBinaryPaths []string) int {
	score := 0

	if check.InputEventFilesCheck(inputCandidate) {
		score += 10
	}

	if check.InputEventAdditionalFilesCheck(inputCandidate) {
			score += 8
		}

	if check.LongTimeInputEventCheck(inputCandidate) {
		score += 12
	}

	if check.LongActiveInputAccessCheck(inputCandidate) {
		score += 30
	}

	if check.ShortTimeInputEventCheck(inputCandidate) {
		score += 10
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
	score := 60

	if check.NoReferencesCheck(kernelCandidate) {
		score += 10
	}

	if check.OutsideLibModuleCheck(kernelCandidate) {
		score += 20
		return score
	}

	if check.NoLicenseCheck(kernelCandidate) {
		score += 10
	}

	if check.NoLicenseAndReferencesCheck(kernelCandidate) {
		score = int(float32(score) * 1.1)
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

func tryCastInputCandidate(candidate candidates.ICandidate) *candidates.InputEventCandidate {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if isInputEventCandidate {
		return inputCandidate
	}
	return nil
}

func tryCastGraphicalCandidate(candidate candidates.ICandidate) *candidates.GraphicalCandidate {
	graphicalCandidate, isGraphicalCandidate := candidate.(*candidates.GraphicalCandidate)
	if isGraphicalCandidate {
		return graphicalCandidate
	}
	return nil
}

func tryCastKernelCandidate(candidate candidates.ICandidate) *candidates.KernelCandidate {
	kernelCandidate, isKernalCandidate := candidate.(*candidates.KernelCandidate)
	if isKernalCandidate {
		return kernelCandidate
	}
	return nil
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

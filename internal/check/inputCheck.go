package check

import (
	"fmt"
	"strings"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

const longInputEventThreshold = 20 * time.Minute
const shortInputEventThreshold = 500 * time.Millisecond

func NetworkCheck(candidate candidates.ICandidate) bool {
	return len(candidate.GetNetworkInformation().NetworkConnections) != 0
}

func WriteAccessCheck(candidate candidates.ICandidate) bool {
	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
		if openFile.Access == "write" || openFile.Access == "" {
			return true
		}
	}
	return false
}

func LongTimeInputEventCheck(candidate candidates.ICandidate) bool {
	duration, hasActiveInputEventDuration := activeInputEventDuration(candidate)
	result := hasActiveInputEventDuration && duration > longInputEventThreshold
	debugInputEventLifetime("LongTimeInputEventCheck", candidate, duration, hasActiveInputEventDuration, result)
	return result
}

func ShortTimeInputEventCheck(candidate candidates.ICandidate) bool {
	duration, hasActiveInputEventDuration := activeInputEventDuration(candidate)
	result := hasActiveInputEventDuration && duration <= shortInputEventThreshold
	debugInputEventLifetime("ShortTimeInputEventCheck", candidate, duration, hasActiveInputEventDuration, result)
	return result
}

func activeInputEventDuration(candidate candidates.ICandidate) (time.Duration, bool) {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		debugInputEvent("activeInputEventDuration", candidate, "off")
		return 0, false
	}

	reference := time.Now()
	if reference.Before(inputCandidate.OpenedAt) {
		debugInputEvent("activeInputEventDuration", candidate, "future")
		return 0, false
	}

	duration := reference.Sub(inputCandidate.OpenedAt)
	debugInputEvent("activeInputEventDuration", candidate, fmt.Sprintf("d=%s", duration))
	return duration, true
}

func BurstWriteAfterInputStartCheck(candidate candidates.ICandidate) bool {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return false
	}

	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
		if openFile.Access == "write" || openFile.Access == "" {
			return true
		}
	}
	return false
}

func UnknownBinaryCheck(candidate candidates.ICandidate, knownBinaryPaths []string) bool {
	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
		if openFile.Access == "write" || openFile.Access == "" {
			if isUnknownBinaryPath(openFile.Path, knownBinaryPaths) {
				return true
			}
		}
	}
	return false
}

func isUnknownBinaryPath(path string, knownBinaryPaths []string) bool {
	path = strings.TrimSpace(path)
	if path == "" {
		return false
	}

	lowerPath := strings.ToLower(path)
	for _, knownPath := range knownBinaryPaths {
		if lowerPath == strings.ToLower(strings.TrimSpace(knownPath)) {
			return false
		}
	}

	return true
}

func debugInputEvent(scope string, candidate candidates.ICandidate, message string) {
	if logger.AppLogger == nil {
		return
	}

	if candidate == nil {
		logger.AppLogger.Debug(fmt.Sprintf("[CHECK][%s] candidate=nil %s", scope, message))
		return
	}

	logger.AppLogger.Debug(fmt.Sprintf("[CHECK][%s] pid=%d type=%s %s", scope, candidate.GetPID(), candidate.GetType(), message))
}

func debugInputEventLifetime(scope string, candidate candidates.ICandidate, duration time.Duration, hasDuration bool, result bool) {
	if logger.AppLogger == nil {
		return
	}

	if inputCandidate, ok := candidate.(*candidates.InputEventCandidate); ok {
		logger.AppLogger.Debug(fmt.Sprintf("[CHECK][%s] pid=%d cnt=%d d=%s ok=%t", scope, candidate.GetPID(), inputCandidate.AccessCount, duration, result))
		return
	}

	logger.AppLogger.Debug(fmt.Sprintf("[CHECK][%s] pid=%d d=%s ok=%t", scope, candidate.GetPID(), duration, result))
}
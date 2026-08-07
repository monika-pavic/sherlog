package check

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

const longInputEventThreshold = 20 * time.Minute
const shortInputEventThreshold = 500 * time.Millisecond

var debugLogCache = struct {
	sync.Mutex
	last map[string]string
}{last: make(map[string]string)}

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
	return durationBasedInputEventCheck(candidate, func(d time.Duration) bool { return d > longInputEventThreshold }, "LongTimeInputEventCheck")
}

func ShortTimeInputEventCheck(candidate candidates.ICandidate) bool {
	return durationBasedInputEventCheck(candidate, func(d time.Duration) bool { return d <= shortInputEventThreshold }, "ShortTimeInputEventCheck")
}

func LongActiveInputAccessCheck(candidate candidates.ICandidate) bool {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate {
		debugInputEvent("LongActiveInputAccessCheck", candidate, "state=not-input-candidate")
		return false
	}

	if len(inputCandidate.EventFiles) == 0 {
		debugInputEvent("LongActiveInputAccessCheck", candidate, "state=no-event-files")
		return false
	}

	return durationBasedInputEventCheck(candidate, func(d time.Duration) bool { return d > longInputEventThreshold }, "LongActiveInputAccessCheck")
}

func durationBasedInputEventCheck(candidate candidates.ICandidate, durationCondition func(time.Duration) bool, checkName string) bool {
	duration, has, status := activeInputEventDuration(candidate)
	result := has && durationCondition(duration)
	debugInputEventLifetime(checkName, candidate, status)
	return result
}

func activeInputEventDuration(candidate candidates.ICandidate) (time.Duration, bool, string) {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return 0, false, "state=off"
	}

	now := time.Now()
	if now.Before(inputCandidate.OpenedAt) {
		return 0, false, "state=future"
	}

	duration := now.Sub(inputCandidate.OpenedAt)
	return duration, true, fmt.Sprintf("state=active age=%s", duration.Truncate(time.Minute))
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
	normalizedKnown := helpers.Map(knownBinaryPaths, func(s string) string { return strings.ToLower(strings.TrimSpace(s)) })

	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
		if openFile.Access == "write" || openFile.Access == "" {
			lowerPath := strings.ToLower(strings.TrimSpace(openFile.Path))
			if !helpers.Contains(normalizedKnown, func(k string) bool { return k == lowerPath }) {
				return true
			}
		}
	}
	return false
}

func debugInputEvent(scope string, candidate candidates.ICandidate, message string) {
	if logger.AppLogger == nil {
		return
	}

	logDebugOnce(scope, candidate, message)
}

func debugInputEventLifetime(scope string, candidate candidates.ICandidate, message string) {
	if logger.AppLogger == nil {
		return
	}

	logDebugOnce(scope, candidate, message)
}

func formatCheckLog(scope string, candidate candidates.ICandidate, fields ...string) string {
	parts := []string{fmt.Sprintf("[CHECK][%s]", scope)}

	if candidate == nil {
		parts = append(parts, "pid=nil", "type=nil")
	} else {
		parts = append(parts, fmt.Sprintf("pid=%d", candidate.GetPID()), fmt.Sprintf("type=%s", candidateTypeName(candidate)))
	}

	parts = append(parts, fields...)
	return strings.Join(parts, " ")
}

func logDebugOnce(scope string, candidate candidates.ICandidate, message string) {
	logLine := formatCheckLog(scope, candidate, message)
	cacheKey := debugLogKey(scope, candidate)

	debugLogCache.Lock()
	defer debugLogCache.Unlock()

	if debugLogCache.last[cacheKey] == logLine {
		return
	}

	debugLogCache.last[cacheKey] = logLine
	logger.AppLogger.Debug(logLine)
}

func debugLogKey(scope string, candidate candidates.ICandidate) string {
	if candidate == nil {
		return scope + "|nil|nil"
	}

	return fmt.Sprintf("%s|%d|%s", scope, candidate.GetPID(), candidateTypeName(candidate))
}

func candidateTypeName(candidate candidates.ICandidate) string {
	switch candidate.(type) {
	case *candidates.InputEventCandidate:
		return "INPUTEVENT"
	case *candidates.GraphicalCandidate:
		return "GRAPHICAL"
	case *candidates.KernelCandidate:
		return "KERNEL"
	default:
		return "UNKNOWN"
	}
}

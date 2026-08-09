package check

import (
	"fmt"
	"strings"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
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

func InputEventFilesCheck(inputCandidate *candidates.InputEventCandidate) bool {
	return len(inputCandidate.EventFiles) > 0
}

func InputEventAdditionalFilesCheck(inputCandidate *candidates.InputEventCandidate) bool {
	return len(inputCandidate.EventFiles) > 1
}
func LongTimeInputEventCheck(inputCandidate *candidates.InputEventCandidate) bool {
	return durationBasedInputEventCheck(inputCandidate, func(d time.Duration) bool { return d > longInputEventThreshold }, "LongTimeInputEventCheck")
}

func ShortTimeInputEventCheck(inputCandidate *candidates.InputEventCandidate) bool {
	return durationBasedInputEventCheck(inputCandidate, func(d time.Duration) bool { return d <= shortInputEventThreshold }, "ShortTimeInputEventCheck")
}

func LongActiveInputAccessCheck(inputCandidate *candidates.InputEventCandidate) bool {
	if inputCandidate == nil {
		if logger.AppLogger != nil {
			logger.AppLogger.Debug("[CHECK][LongActiveInputAccessCheck] state=not-input-candidate")
		}
		return false
	}

	if len(inputCandidate.EventFiles) == 0 {
		if logger.AppLogger != nil {
			logger.AppLogger.Debug(fmt.Sprintf("[CHECK][LongActiveInputAccessCheck] pid=%d type=INPUTEVENT state=no-event-files", inputCandidate.GetPID()))
		}
		return false
	}

	return durationBasedInputEventCheck(inputCandidate, func(d time.Duration) bool { return d > longInputEventThreshold }, "LongActiveInputAccessCheck")
}

func durationBasedInputEventCheck(inputCandidate *candidates.InputEventCandidate, durationCondition func(time.Duration) bool, checkName string) bool {
	duration, has, status := activeInputEventDuration(inputCandidate)
	result := has && durationCondition(duration)
	if logger.AppLogger != nil {
		if inputCandidate == nil {
			logger.AppLogger.Debug(fmt.Sprintf("[CHECK][%s] pid=nil type=nil %s", checkName, status))
		} else {
			logger.AppLogger.Debug(fmt.Sprintf("[CHECK][%s] pid=%d type=INPUTEVENT %s", checkName, inputCandidate.GetPID(), status))
		}
	}
	return result
}

func activeInputEventDuration(inputCandidate *candidates.InputEventCandidate) (time.Duration, bool, string) {
	if inputCandidate == nil {
		return 0, false, "state=off"
	}

	if inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return 0, false, "state=off"
	}

	now := time.Now()
	if now.Before(inputCandidate.OpenedAt) {
		return 0, false, "state=future"
	}
	duration := now.Sub(inputCandidate.OpenedAt)
	return duration, true, fmt.Sprintf("state=active age=%s", duration.Truncate(time.Minute))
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

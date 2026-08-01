package check

import (
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

const longInputEventThreshold = 30 * time.Minute
const shortInputEventThreshold = 15 * time.Second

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
	return hasActiveInputEventDuration && duration > longInputEventThreshold
}

func ShortTimeInputEventCheck(candidate candidates.ICandidate) bool {
	duration, hasActiveInputEventDuration := activeInputEventDuration(candidate)
	return hasActiveInputEventDuration && duration <= shortInputEventThreshold
}

func activeInputEventDuration(candidate candidates.ICandidate) (time.Duration, bool) {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return 0, false
	}

	reference := time.Now()
	if reference.Before(inputCandidate.OpenedAt) {
		return 0, false
	}

	return reference.Sub(inputCandidate.OpenedAt), true
}

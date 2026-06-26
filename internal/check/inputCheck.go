package check

import (
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

const longInputEventThreshold = 30 * time.Minute

func FirstCheck(candidate candidates.ICandidate) {
	logger.AppLogger.Info(candidate.ToString())
}

func NetworkCheck(candidate candidates.ICandidate) bool {
	return len(candidate.GetNetworkInformation().NetworkConnections) != 0
}

func OpenFileCheck(candidate candidates.ICandidate) bool {
	return len(candidate.GetOpenFileInformation().OpenFiles) != 0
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
	inputCandidate, ok := candidate.(*candidates.InputEventCandidate)
	if !ok {
		return false
	}

	if inputCandidate.OpenedAt.IsZero() {
		return false
	}

	return time.Since(inputCandidate.OpenedAt) > longInputEventThreshold
}

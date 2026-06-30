package check

import (
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

const longInputEventThreshold = 30 * time.Minute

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
	return false
}

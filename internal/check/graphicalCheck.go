package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
)

func GraphicalNetworkActivityCheck(candidate candidates.ICandidate) bool {
	if !isGraphicalCandidate(candidate) {
		return false
	}

	return len(candidate.GetNetworkInformation().NetworkConnections) != 0
}

func GraphicalWriteAccessCheck(candidate candidates.ICandidate) bool {
	if !isGraphicalCandidate(candidate) {
		return false
	}

	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
		if openFile.Access == "write" || openFile.Access == "" {
			return true
		}
	}

	return false
}

func isGraphicalCandidate(candidate candidates.ICandidate) bool {
	return candidate != nil && candidate.GetType() == candidates.Graphical
}

func GraphicalActiveWindowCheck(candidate candidates.ICandidate) bool {
	return !helpers.Contains(this.activeWindows, func(pid int) bool {
		return pid == candidate.GetPID()
	})
}

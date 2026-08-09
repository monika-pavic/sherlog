package check

import (
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/xorg"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
)

func GraphicalActiveWindowCheck(graphicalCandidate *candidates.GraphicalCandidate) bool {
	return !helpers.Contains(xorg.ActiveWindows, func(pid int) bool {
		return pid == graphicalCandidate.GetPID()
	})
}

func GraphicalX11SocketCheck(graphicalCandidate *candidates.GraphicalCandidate) bool {
	return strings.TrimSpace(graphicalCandidate.X11SocketPath) != ""
}

func GraphicalOpenFilesCheck(graphicalCandidate *candidates.GraphicalCandidate) bool {
	return len(graphicalCandidate.OpenFile.OpenFiles) > 0
}


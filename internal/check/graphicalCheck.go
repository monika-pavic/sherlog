package check

import (
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/xorg"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
)

// Checks whether the graphical candidate is not currently active in the window list.
func GraphicalActiveWindowCheck(graphicalCandidate *candidates.GraphicalCandidate) bool {
	return !helpers.Contains(xorg.ActiveWindows, func(pid int) bool {
		return pid == graphicalCandidate.GetPID()
	})
}

// Checks whether the graphical candidate has an X11 socket path.
func GraphicalX11SocketCheck(graphicalCandidate *candidates.GraphicalCandidate) bool {
	return strings.TrimSpace(graphicalCandidate.X11SocketPath) != ""
}

// Checks whether the graphical candidate has open files attached.
func GraphicalOpenFilesCheck(graphicalCandidate *candidates.GraphicalCandidate) bool {
	return len(graphicalCandidate.OpenFile.OpenFiles) > 0
}

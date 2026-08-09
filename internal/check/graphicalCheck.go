package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/xorg"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
)

func GraphicalActiveWindowCheck(graphicalCandidate candidates.GraphicalCandidate) bool {
	return !helpers.Contains(xorg.ActiveWindows, func(pid int) bool {
		return pid == graphicalCandidate.GetPID()
	})
}

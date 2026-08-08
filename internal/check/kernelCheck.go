package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

func OutsideLibModuleCheck(candidate candidates.ICandidate) bool {
	if candidate.GetType() != candidates.Kernel {
		return false
	}

	kernelCandidate, isInputEventCandidate := candidate.(*candidates.KernelCandidate)
	if !isInputEventCandidate {
		return false
	}

	return kernelCandidate.GetModuleInformation().Path == "outside /lib/module"
}

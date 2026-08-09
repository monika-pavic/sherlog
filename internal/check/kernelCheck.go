package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

func OutsideLibModuleCheck(kernelCandidate *candidates.KernelCandidate) bool {
	return kernelCandidate.GetModuleInformation().Path == "outside /lib/modules"
}

func NoReferencesCheck(kernelCandidate *candidates.KernelCandidate) bool {
	return kernelCandidate.GetModuleInformation().RefCount == 0
}

func NoLicenseCheck(kernelCandidate *candidates.KernelCandidate) bool {
	return kernelCandidate.GetModuleInformation().License == ""
}

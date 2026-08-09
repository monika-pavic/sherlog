package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

// Checks whether the kernel module is loaded from a path outside the standard modules directory.
func OutsideLibModuleCheck(kernelCandidate *candidates.KernelCandidate) bool {
	return kernelCandidate.GetModuleInformation().Path == "outside /lib/modules"
}

// Checks whether the kernel module has no references.
func NoReferencesCheck(kernelCandidate *candidates.KernelCandidate) bool {
	return kernelCandidate.GetModuleInformation().RefCount == 0
}

// Checks whether the kernel module has no license information.
func NoLicenseCheck(kernelCandidate *candidates.KernelCandidate) bool {
	return kernelCandidate.GetModuleInformation().License == ""
}

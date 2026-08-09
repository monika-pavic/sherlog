package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

// Checks whether the candidate combines suspicious privilege-related signals.
func PrivilegeContextCheck(candidate candidates.ICandidate, knownBinaryPaths []string) bool {
	return UnknownBinaryCheck(candidate, knownBinaryPaths) && WriteAccessCheck(candidate) && NetworkCheck(candidate)
}

// Checks whether the candidate has both write access and network activity.
func WriteAccessWithNetworkCheck(candidate candidates.ICandidate) bool {
	return WriteAccessCheck(candidate) && NetworkCheck(candidate)
}

// Checks whether the kernel candidate lacks both license and reference information.
func NoLicenseAndReferencesCheck(candidate *candidates.KernelCandidate) bool {
	return NoLicenseCheck(candidate) && NoReferencesCheck(candidate)
}

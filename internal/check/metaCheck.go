package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

func PrivilegeContextCheck(candidate candidates.ICandidate, knownBinaryPaths []string) bool {
	return UnknownBinaryCheck(candidate, knownBinaryPaths) && WriteAccessCheck(candidate) && NetworkCheck(candidate)
}

func WriteAccessWithNetworkCheck(candidate candidates.ICandidate) bool {
	return WriteAccessCheck(candidate) && NetworkCheck(candidate)
}

func NoLicenseAndReferencesCheck(candidate *candidates.KernelCandidate) bool {
	return NoLicenseCheck(candidate) && NoReferencesCheck(candidate)
}

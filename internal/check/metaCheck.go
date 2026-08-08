package check

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

func privilegeContextCheck(candidate candidates.ICandidate, knownBinaryPaths []string) bool {
	return UnknownBinaryCheck(candidate, knownBinaryPaths) && WriteAccessCheck(candidate) && NetworkCheck(candidate)
}

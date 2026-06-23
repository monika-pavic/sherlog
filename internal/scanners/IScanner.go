package scanners

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

// Scanner is the common interface for all scanners.
// Each scanner returns its concrete result slice.
type IScanner interface {
	Scan() ([]candidates.ICandidate, error)
	GetType() candidates.CandidateType
}

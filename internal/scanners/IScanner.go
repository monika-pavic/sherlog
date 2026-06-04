package scanners

import (
	"fmt"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	graphicalinput "gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/graphical_input"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
)

// Scanner is the common interface for all scanners.
// Each scanner returns its concrete result slice.
type IScanner interface {
	Scan() ([]candidates.ICandidate, error)
	GetType() string
}

type ScannerType string

const (
	DevInput  ScannerType = "devInput"
	Graphical ScannerType = "graphical"
)

type ScannerFactory struct{}

func CreateScanner(candidateType ScannerType) (IScanner, error) {
	switch candidateType {
	case DevInput:
		sc, err := input_events.NewInputEventScanner("/dev/input/")
		if err != nil {
			return nil, err
		}
		return sc, nil
	case Graphical:
		return &graphicalinput.GraphicalScanner{}, nil
	default:
		return nil, fmt.Errorf("unknown candidate type: %s", candidateType)
	}
}

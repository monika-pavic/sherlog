package detectorbridge

import (
	"encoding/json"
	"os"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

const DefaultDetectorResultsPath = "/tmp/sherlog-detector.json"

type DetectorResult struct {
	PID        int      `json:"pid"`
	EventFiles []string `json:"event_files"`
}

type DetectorBridgeScanner struct {
	resultsPath string
}

func NewDetectorBridgeScanner(resultsPath string) *DetectorBridgeScanner {
	if resultsPath == "" {
		resultsPath = DefaultDetectorResultsPath
	}
	return &DetectorBridgeScanner{resultsPath: resultsPath}
}

func (s *DetectorBridgeScanner) GetType() candidates.CandidateType {
	return candidates.Input
}

func (s *DetectorBridgeScanner) Scan() ([]candidates.ICandidate, error) {
	data, err := os.ReadFile(s.resultsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var results []DetectorResult
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, err
	}

	out := make([]candidates.ICandidate, 0, len(results))
	for _, result := range results {
		candidate, err := candidates.CreateCandidate(candidates.Input, result.PID)
		if err != nil {
			continue
		}
		if inputCandidate, ok := candidate.(*candidates.InputEventCandidate); ok {
			inputCandidate.EventFiles = append([]string(nil), result.EventFiles...)
		}
		out = append(out, candidate)
	}

	return out, nil
}

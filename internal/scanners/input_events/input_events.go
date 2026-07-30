package input_events

import (
	"errors"
	"fmt"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

// EventFileScanner scans a folder for event nodes and finds PIDs holding them.
type EventFileScanner struct {
	folder  string
	filter  func(string) ([]string, error)
	checker func(string) bool
}

func (efs *EventFileScanner) GetType() candidates.CandidateType {
	return candidates.Input
}

// Constructs the default /dev/input event scanner and initializes its lsof checker.
func NewInputEventScanner(folder string) (*EventFileScanner, error) {
	files, err := ListRelevantEvents(folder)
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(files))
	for _, f := range files {
		set[f] = struct{}{}
	}
	chk, err := generateInputEventChecker(set)
	if err != nil {
		return nil, err
	}
	return &EventFileScanner{folder: folder, filter: ListRelevantEvents, checker: chk}, nil
}

// Constructs a scanner with generic filter and checker, useful for testing with mock data.
func NewGenericInputEventScanner(folder string, filter func(string) ([]string, error), checker func(string) bool) (*EventFileScanner, error) {
	files, err := filter(folder)
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(files))
	for _, f := range files {
		set[f] = struct{}{}
	}

	return &EventFileScanner{folder: folder, filter: filter, checker: checker}, nil
}

// Scan discovers processes that currently hold relevant input-event files and returns them as candidates.
func (s *EventFileScanner) Scan() ([]candidates.ICandidate, error) {
	eventFiles, err := s.filter(s.folder)
	if err != nil {
		logger.AppLogger.Error("[SCANNER] Error listing relevant events", err)
		return nil, err
	}

	for _, event := range eventFiles {
		logger.AppLogger.Debug("[SCANNER] Found relevant event: " + event)
	}

	if s.checker == nil {
		return nil, errors.New("[SCANNER] No checker configured for scanner")
	}

	results, err := ScanEventFiles(s.checker)
	if err != nil {
		logger.AppLogger.Error("[SCANNER] Error during scan: ", err)
		return nil, err
	}

	// Please Refactor: Collect croutines should start after appending candidates to candidateList!
	result := make([]candidates.ICandidate, 0, len(results))
	for pid := range results {
		can, err := candidates.CreateCandidate(candidates.Input, pid)
		if err != nil {
			continue
		}
		if inputCan, isInputEventCandidate := can.(*candidates.InputEventCandidate); isInputEventCandidate {
			inputCan.EventFiles = append(inputCan.EventFiles[:0], results[pid]...)
		}
		result = append(result, can)
	}
	for _, r := range result {
		logger.AppLogger.Debug(fmt.Sprintf("[SCANNER] Return relevant candidate: %d", r.GetPID()))
	}
	return result, nil
}

// Returns a checker that keeps the scanner focused on the configured input-event files.
func generateInputEventChecker(eventFileSet map[string]struct{}) (func(string) bool, error) {
	checker := func(path string) bool {
		path = strings.TrimSuffix(path, " (deleted)")
		_, isRelevantEventFile := eventFileSet[path]
		return isRelevantEventFile
	}
	return checker, nil
}

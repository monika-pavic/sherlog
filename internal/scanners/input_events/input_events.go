package input_events

import (
	"errors"
	"log"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/types"
)

// EventFileScanner scans a folder for event nodes and finds PIDs holding them.
type EventFileScanner struct {
	folder  string
	filter  func(string) ([]string, error)
	checker func(string) bool
}

var _ scanners.Scanner[types.EventFilesResult] = (*EventFileScanner)(nil)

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

//Scan for processes that have relevant event files open.
func (s *EventFileScanner) Scan() ([]types.EventFilesResult, error) {
	eventFiles, err := s.filter(s.folder)
	if err != nil {
		log.Println("Error listing relevant events:", err)
		return nil, err
	}

	for _, e := range eventFiles {
		log.Printf("Found relevant event %s", e)
	}

	if s.checker == nil {
		return nil, errors.New("no checker configured for scanner")
	}

	results, err := ScanEventFiles(s.checker)
	if err != nil {
		log.Println("Error during scan:", err)
		return nil, err
	}

	result := make([]types.EventFilesResult, 0, len(results))
	for pid, files := range results {
		result = append(result, types.EventFilesResult{PID: pid, EventFiles: files})
	}

	return result, nil
}

// Returns a function that checks if a given path is in the set of relevant event files.
func generateInputEventChecker(eventFileSet map[string]struct{}) (func(string) bool, error) {
	checker := func(path string) bool {
		path = strings.TrimSuffix(path, " (deleted)")
		_, ok := eventFileSet[path]
		return ok
	}
	return checker, nil
}

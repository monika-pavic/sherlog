package input_events

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type EventLifetime struct {
	PID       int
	Path      string
	OpenedAt  time.Time
	ClosedAt  *time.Time
	LastSeenAt time.Time
	Active    bool
}

// EventFileScanner scans a folder for event nodes and finds PIDs holding them.
type EventFileScanner struct {
	folder  string
	filter  func(string) ([]string, error)
	checker func(string) bool
	clock   func() time.Time
	mu      sync.Mutex
	life    map[string]*EventLifetime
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
	return &EventFileScanner{folder: folder, filter: ListRelevantEvents, checker: chk, clock: time.Now, life: make(map[string]*EventLifetime)}, nil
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

	return &EventFileScanner{folder: folder, filter: filter, checker: checker, clock: time.Now, life: make(map[string]*EventLifetime)}, nil
}

// Scan for processes that have relevant event files open.
func (s *EventFileScanner) Scan() ([]candidates.ICandidate, error) {
	if s.clock == nil {
		s.clock = time.Now
	}
	if s.life == nil {
		s.life = make(map[string]*EventLifetime)
	}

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

	observed := s.updateLifetime(results)

	// Please Refactor: Collect croutines should start after appending candidates to candidateList!
	result := make([]candidates.ICandidate, 0, len(results))
	for pid := range results {
		can, err := candidates.CreateCandidate(candidates.Input, pid)
		if err != nil {
			continue
		}
		if inputCan, ok := can.(*candidates.InputEventCandidate); ok {
			inputCan.EventFiles = append(inputCan.EventFiles[:0], results[pid]...)
			inputCan.OpenedAt = earliestOpenedAt(observed, pid)
			inputCan.LastSeenAt = s.clock()
		}
		result = append(result, can)
	}
	for _, r := range result {
		logger.AppLogger.Debug(fmt.Sprintf("[SCANNER] Return relevant candidate: %d", r.GetPID()))
	}
	return result, nil
}

// Timeline returns the known lifetime history for observed event/device pairs.
func (s *EventFileScanner) Timeline() []EventLifetime {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]EventLifetime, 0, len(s.life))
	for _, lifetime := range s.life {
		result = append(result, *lifetime)
	}
	return result
}

func (s *EventFileScanner) updateLifetime(results map[int][]string) []EventLifetime {
	now := s.clock()
	current := make(map[string]struct{})

	s.mu.Lock()
	defer s.mu.Unlock()

	for pid, paths := range results {
		for _, path := range paths {
			key := lifetimeKey(pid, path)
			current[key] = struct{}{}

			lifetime, ok := s.life[key]
			if !ok {
				lifetime = &EventLifetime{PID: pid, Path: path, OpenedAt: now}
				s.life[key] = lifetime
			} else if lifetime.ClosedAt != nil {
				lifetime.OpenedAt = now
				lifetime.ClosedAt = nil
			}

			lifetime.PID = pid
			lifetime.Path = path
			lifetime.LastSeenAt = now
			lifetime.Active = true
		}
	}

	for key, lifetime := range s.life {
		if _, ok := current[key]; ok {
			continue
		}
		if lifetime.Active {
			closedAt := now
			lifetime.ClosedAt = &closedAt
			lifetime.Active = false
		}
	}

	observed := make([]EventLifetime, 0, len(results))
	for pid, paths := range results {
		for _, path := range paths {
			if lifetime, ok := s.life[lifetimeKey(pid, path)]; ok {
				observed = append(observed, *lifetime)
			}
		}
	}

	return observed
}

func lifetimeKey(pid int, path string) string {
	return fmt.Sprintf("%d|%s", pid, path)
}

func earliestOpenedAt(observed []EventLifetime, pid int) time.Time {
	var earliest time.Time
	for _, lifetime := range observed {
		if lifetime.PID != pid {
			continue
		}
		if earliest.IsZero() || lifetime.OpenedAt.Before(earliest) {
			earliest = lifetime.OpenedAt
		}
	}
	return earliest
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

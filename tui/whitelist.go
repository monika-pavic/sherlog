package tui

// Lädt, speichert und verwaltet die lokale Prozess-Whitelist.

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

type whitelistStore struct {
	mu      sync.RWMutex
	path    string
	entries map[string]struct{}
}

func defaultWhitelistPath() string {
	return filepath.Join(os.Getenv("HOME"), ".config", "sherlog", "whitelist.txt")
}

func newWhitelistStore(path string) *whitelistStore {
	store := &whitelistStore{
		path:    path,
		entries: make(map[string]struct{}),
	}
	store.load()
	return store
}

func (w *whitelistStore) load() {
	if w == nil {
		return
	}

	os.MkdirAll(filepath.Dir(w.path), 0755)
	data, err := os.ReadFile(w.path)
	if err != nil {
		return
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	for _, name := range strings.Split(string(data), "\n") {
		name = strings.TrimSpace(name)
		if name != "" {
			w.entries[name] = struct{}{}
		}
	}
}

func (w *whitelistStore) add(name string) {
	if w == nil {
		return
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	w.entries[name] = struct{}{}
	w.save()
}

func (w *whitelistStore) remove(name string) {
	if w == nil {
		return
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.entries, name)
	w.save()
}

func (w *whitelistStore) contains(name string) bool {
	if w == nil {
		return false
	}

	w.mu.RLock()
	defer w.mu.RUnlock()
	_, ok := w.entries[name]
	return ok
}

func (w *whitelistStore) count() int {
	if w == nil {
		return 0
	}

	w.mu.RLock()
	defer w.mu.RUnlock()
	return len(w.entries)
}

func (w *whitelistStore) save() {
	lines := make([]string, 0, len(w.entries))
	for name := range w.entries {
		lines = append(lines, name)
	}
	os.WriteFile(w.path, []byte(strings.Join(lines, "\n")), 0644)
}

func (m Model) whitelistedCandidates() []api.ProcessCandidate {
	if m.whitelist.count() == 0 || len(m.allCandidates) == 0 {
		return nil
	}

	candidates := make([]api.ProcessCandidate, 0, m.whitelist.count())
	for _, candidate := range m.allCandidates {
		if m.whitelist.contains(candidateName(candidate)) {
			candidates = append(candidates, candidate)
		}
	}
	return sortedCandidatesByRisk(candidates)
}

func (m Model) maxWhitelistRisk() (int, bool) {
	highest := -1
	for _, candidate := range m.allCandidates {
		if m.whitelist.contains(candidateName(candidate)) && candidate.Score > highest {
			highest = candidate.Score
		}
	}
	if highest < 0 {
		return 0, false
	}
	return highest, true
}

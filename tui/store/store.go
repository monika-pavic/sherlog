package store

// Lädt, speichert und verwaltet die lokale Prozess-Whitelist.

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var whitelistPath = filepath.Join(os.Getenv("HOME"), ".config", "sherlog", "whitelist.txt")

type Whitelist struct {
	mu      sync.RWMutex
	entries map[string]struct{}
}

var GlobalWhitelist = &Whitelist{entries: make(map[string]struct{})}

func Init() {
	os.MkdirAll(filepath.Dir(whitelistPath), 0755)
	data, err := os.ReadFile(whitelistPath)
	if err != nil {
		return
	}
	for _, name := range strings.Split(string(data), "\n") {
		name = strings.TrimSpace(name)
		if name != "" {
			GlobalWhitelist.entries[name] = struct{}{}
		}
	}
}

func (w *Whitelist) Add(processName string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.entries[processName] = struct{}{}
	w.save()
}

func (w *Whitelist) Remove(processName string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.entries, processName)
	w.save()
}

func (w *Whitelist) Contains(processName string) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	_, ok := w.entries[processName]
	return ok
}

func (w *Whitelist) List() []string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := make([]string, 0, len(w.entries))
	for name := range w.entries {
		result = append(result, name)
	}
	return result
}

func (w *Whitelist) save() {
	lines := make([]string, 0, len(w.entries))
	for name := range w.entries {
		lines = append(lines, name)
	}
	os.WriteFile(whitelistPath, []byte(strings.Join(lines, "\n")), 0644)
}

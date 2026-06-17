package graphicalinput

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

type GraphicalScanner struct{}

var knownSafeProcesses = []string{
	"firefox", "gnome-shell", "code", "xterm", "kitty",
	"alacritty", "nautilus", "Xwayland", "plasma", "kwin",
	"sway", "waybar", "mutter", "gdm", "weston",
}

func (s *GraphicalScanner) GetType() string {
	return "Graphical"
}

// Scan findet alle verdächtigen X11 Prozesse
func (s *GraphicalScanner) Scan() ([]candidates.ICandidate, error) {
	pids, err := getX11PIDs()
	if err != nil {
		return nil, err
	}

	var results []candidates.ICandidate
	for _, pid := range pids {
		// Vorfilter: nur verdächtige Prozesse als Candidate erstellen
		name := getProcessName(pid)
		if !isSuspicious(name) {
			continue
		}

		new, err := candidates.CreateCandidate(candidates.Graphical, pid)
		if err != nil {
			continue
		}
		results = append(results, new)
	}
	return results, nil
}

// getX11PIDs findet alle PIDs die X11 Socket offen haben UND libXi.so geladen haben
func getX11PIDs() ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	var pids []int
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		if hasX11Socket(pid) && hasXInputLib(pid) {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

// hasX11Socket prüft ob Prozess mit Xorg verbunden ist
func hasX11Socket(pid int) bool {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		link, err := os.Readlink(fdDir + "/" + entry.Name())
		if err != nil {
			continue
		}
		if strings.Contains(link, ".X11-unix") {
			return true
		}
	}
	return false
}

// hasXInputLib prüft ob Prozess libXi.so geladen hat (XInput2)
func hasXInputLib(pid int) bool {
	data, _ := os.ReadFile(fmt.Sprintf("/proc/%d/maps", pid))
	return strings.Contains(string(data), "libXi.so")
}

// getProcessName liest den Prozessnamen aus /proc/<pid>/comm
func getProcessName(pid int) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	if err != nil {
		return "Unknown"
	}
	return strings.TrimSpace(string(data))
}

// isSuspicious prüft ob ein Prozess verdächtig ist
func isSuspicious(name string) bool {
	for _, safe := range knownSafeProcesses {
		if strings.EqualFold(name, safe) {
			return false
		}
	}
	return true
}

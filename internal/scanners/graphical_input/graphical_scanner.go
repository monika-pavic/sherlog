package graphicalinput

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
)

type GraphicalResult struct {
	WindowName string
	ProcessID  int
	// IsSuspicious bool
	// CmdLine      string
	// UserID       string
	// HasInputFD   bool
	// SuspReason   string
}

type GraphicalScanner struct{}

// Please do not whitelist process names
var knownSafeProcesses = []string{
	"firefox", "gnome-shell", "code", "xterm", "kitty",
	"alacritty", "nautilus", "Xwayland", "plasma", "kwin",
	"sway", "waybar", "mutter", "gdm", "weston",
}

func (s *GraphicalScanner) GetType() string {
	return "Graphical"
}

// Liste der PIDs
func (s *GraphicalScanner) Scan() ([]candidates.ICandidate, error) {
	//alle PIDs mit Wayland Sockets
	pids, err := getX11PIDs()
	if err != nil {
		return nil, err
	}
	var results []candidates.ICandidate
	for _, pid := range pids {
		//Prozessname und PID-Code
		name := getProcessName(pid)
		cmdLine := getCmdLine(pid)
		hasInputFD := hasInputDeviceFD(pid)

		suspicious, _ := isSuspicious(name, cmdLine, hasInputFD)

		if !suspicious {
			continue
		}

		new, err := candidates.CreateCandidate(candidates.Graphical, pid)
		if err == nil {
			continue
		}

		results = append(results, new)
	}
	return results, nil
}

func getX11PIDs() ([]int, error) {
	// Alle PIDs aus /proc lesen
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	var pids []int
	for _, entry := range entries {
		// Nur Verzeichnisse die PIDs sind (nur Zahlen)
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		// /proc/<pid>/fd/ scannen nach X11 Socket
		if hasX11Socket(pid) && hasXInputLib(pid) {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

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

func hasXInputLib(pid int) bool {
	data, _ := os.ReadFile(fmt.Sprintf("/proc/%d/maps", pid))
	return strings.Contains(string(data), "libXi.so")
}

// Prozess liest Name direkt aus dem Kernel-Dateisystem
func getProcessName(pid int) string {
	path := fmt.Sprintf("/proc/%s/status", pid)
	data, err := os.ReadFile(path)
	if err != nil {
		return "Unknown"
	}
	//Keine unnötige Zeilenumbrüche
	return strings.TrimSpace(string(data))
}

func getCmdLine(pid int) string {
	path := fmt.Sprintf("/proc/%s/status", pid)
	data, err := os.ReadFile(path)
	if err != nil {
		return "Unknown"
	}
	cleaned := strings.ReplaceAll(string(data), "\x00", " ")
	return strings.TrimSpace(cleaned)
}

func hasInputDeviceFD(pid int) bool {
	isInput := func(path string) bool {
		return strings.HasPrefix(path, "/dev/input")
	}
	matches, err := input_events.ScanEventFiles(isInput)
	if err != nil {
		return false
	}
	_, found := matches[pid]
	return found
}

func isSuspicious(name, cmdLine string, hasXInputLib bool) (bool, string) {

	for _, safe := range knownSafeProcesses {
		if strings.EqualFold(name, safe) {
			return false, ""
		}
	}
	if hasXInputLib {
		return true, "hat libXi.so geladen (XInput2)"
	}
	if strings.Contains(cmdLine, "/tmp/") ||
		strings.Contains(cmdLine, "/.") {
		return true, "läuft aus verdächtigem Pfad: " + cmdLine
	}
	return true, "nicht in bekannter Prozessliste"
}

// func main() {
// 	scanner := &GraphicalScanner{}
// 	results, _ := scanner.Scan()

// 	fmt.Printf("Sherlog Graphical Detection")
// 	if len(results) == 0 {
// 		fmt.Println("Keine aktiven grafische Prozesse")
// 	}
// 	for _, res := range results {
// 		fmt.Printf("Aktiv PID: %s\n", res.getPID())
// 		fmt.Println()
// 	}
// }

// func getUserID(pid int) string {
// 	path := fmt.Sprintf("/proc/%s/status", pid)
// 	data, err := os.ReadFile(path)
// 	if err != nil {
// 		return "Unknown"
// 	}
// 	for _, line := range strings.Split(string(data), "\n") {
// 		if strings.HasPrefix(line, "uid:") {
// 			fields := strings.Fields(line)
// 			if len(fields) >= 2 {
// 				return fields[1]
// 			}
// 		}
// 	}
// 	return "Unknown"
// }

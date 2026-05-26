package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
)

type GraphicalResult struct {
	WindowName   string
	ProcessID    string
	IsSuspicious bool
	CmdLine      string
	UserID       string
	HasInputFD   bool
	SuspReason   string
}
type GraphicalScanner struct{}

var knownSafeProcesses = []string{
	"firefox", "gnome-shell", "code", "xterm", "kitty",
	"alacritty", "nautilus", "Xwayland", "plasma", "kwin",
	"sway", "waybar", "mutter", "gdm", "weston",
}

// Liste der PIDs
func (s *GraphicalScanner) Scan() ([]GraphicalResult, error) {
	//alle PIDs mit Wayland Sockets
	pids, err := getActiveWaylandPIDs()
	if err != nil {
		return nil, err
	}
	var results []GraphicalResult
	for _, pid := range pids {
		//Prozessname und PID-Code
		name := getProcessName(pid)
		cmdLine := getCmdLine(pid)
		userID := getUserID(pid)
		hasInputFD := hasInputDeviceFD(pid)

		suspicious, reason := isSuspicious(name, cmdLine, hasInputFD)

		results = append(results, GraphicalResult{
			WindowName:   name,
			ProcessID:    pid,
			IsSuspicious: suspicious,
			CmdLine:      cmdLine,
			UserID:       userID,
			HasInputFD:   hasInputFD,
			SuspReason:   reason,
		})
	}
	return results, nil
}

// Prozess liest Name direkt aus dem Kernel-Dateisystem
func getProcessName(pid string) string {
	data, err := os.ReadFile("/proc/" + pid + "/comm")
	if err != nil {
		return "Unknown"
	}
	//Keine unnötige Zeilenumbrüche
	return strings.TrimSpace(string(data))
}

// nutzt lsof um grafische Prouzesse zu finden
func getActiveWaylandPIDs() ([]string, error) {

	isWaylandSocket := func(path string) bool {
		return strings.Contains(path, "wayland-0")
	}

	matches, err := input_events.ScanEventFiles(isWaylandSocket)
	if err != nil {
		return nil, err
	}
	var pids []string

	for pid := range matches {
		pids = append(pids, strconv.Itoa(pid))
	}
	return pids, nil
}

func getCmdLine(pid string) string {
	data, err := os.ReadFile("/proc/" + pid + "/cmdline")
	if err != nil {
		return "Unknown"
	}
	cleaned := strings.ReplaceAll(string(data), "\x00", " ")
	return strings.TrimSpace(cleaned)
}

func getUserID(pid string) string {
	data, err := os.ReadFile("/proc/" + pid + "/status")
	if err != nil {
		return "Unknown"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "uid:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				return fields[1]
			}
		}
	}
	return "Unknown"
}

func hasInputDeviceFD(pid string) bool {
	isInput := func(path string) bool {
		return strings.HasPrefix(path, "/dev/input")
	}
	matches, err := input_events.ScanEventFiles(isInput)
	if err != nil {
		return false
	}
	p, _ := strconv.Atoi(pid)
	_, found := matches[p]
	return found
}

func isSuspicious(name, cmdLine string, hasInputFD bool) (bool, string) {

	for _, safe := range knownSafeProcesses {
		if strings.EqualFold(name, safe) {
			return false, ""
		}
	}
	if hasInputFD {
		return true, "öffnet /dev/input/* direkt"
	}
	if strings.Contains(cmdLine, "/tmp/") ||
		strings.Contains(cmdLine, "/.") {
		return true, "läuft aus verdächtigem Pfad: " + cmdLine
	}
	return true, "nicht in bekannter Prozessliste"
}

func main() {
	scanner := &GraphicalScanner{}
	results, _ := scanner.Scan()

	fmt.Printf("Sherlog Graphical Detection")
	if len(results) == 0 {
		fmt.Println("Keine aktiven grafische Prozesse")
	}
	for _, res := range results {
		fmt.Printf("Aktiv: %s [PID: %s]\n", res.WindowName, res.ProcessID)

		fmt.Printf(" CMD:        %s\n", res.CmdLine)
		fmt.Printf(" UID:        %s\n", res.UserID)
		fmt.Printf(" InputFD:    %v\n", res.HasInputFD)
		fmt.Printf(" Suspicious: %v\n", res.IsSuspicious)
		if res.IsSuspicious {
			fmt.Printf(" Grund:  %s\n", res.SuspReason)
		}
		fmt.Println()
	}
}

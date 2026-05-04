package core

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/types"
)

type SuspiciousProcess struct {
	PID        int
	Name       string
	State      string
	PPID       int
	UID        string
	Cmdline    string
	Exe        string
	Cwd        string
	EventFiles []string
	FDs        []FileDescriptor
	Accesses   []AccessFinding
	RiskScore  int
}

type FileDescriptor struct {
	Target string
	Mode   string
}

type AccessFinding struct {
	Name        string
	Description string
	Active      bool
	Severity    string
	Examples    []string
}

func DetectSuspiciousProcesses(inputDir string) ([]SuspiciousProcess, error) {
	scanner, err := input_events.NewInputEventScanner(inputDir)
	if err != nil {
		return nil, err
	}

	results, err := scanner.Scan()
	if err != nil {
		return nil, err
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].PID < results[j].PID
	})

	processes := make([]SuspiciousProcess, 0, len(results))
	for _, result := range results {
		processes = append(processes, AnalyzeSuspiciousProcess(result))
	}

	sort.Slice(processes, func(i, j int) bool {
		if processes[i].RiskScore == processes[j].RiskScore {
			return processes[i].PID < processes[j].PID
		}
		return processes[i].RiskScore > processes[j].RiskScore
	})

	return processes, nil
}

func AnalyzeSuspiciousProcess(result types.EventFilesResult) SuspiciousProcess {
	info := psinfo.NewProcessInfo(int32(result.PID), result.EventFiles)
	descriptors, _ := files.GetOpenFileDescriptors(result.PID)

	p := SuspiciousProcess{
		PID:        info.PID(),
		Name:       info.Name(),
		State:      info.State(),
		PPID:       info.PPID(),
		UID:        uidString(info.UIDs()),
		Cmdline:    fallback(info.Command(), info.Name()),
		Exe:        info.BinaryPath(),
		Cwd:        info.Cwd(),
		EventFiles: info.EventFiles(),
		FDs:        convertFileDescriptors(descriptors),
	}
	p.Accesses = buildAccessList(p)
	p.RiskScore = riskScore(p.Accesses)
	return p
}

func convertFileDescriptors(descriptors []files.OpenFileDescriptor) []FileDescriptor {
	result := make([]FileDescriptor, 0, len(descriptors))
	for _, descriptor := range descriptors {
		result = append(result, FileDescriptor{
			Target: descriptor.Target,
			Mode:   descriptor.Mode,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Target < result[j].Target
	})
	return result
}

func buildAccessList(p SuspiciousProcess) []AccessFinding {
	var (
		readFiles       []string
		writeFiles      []string
		networkSockets  []string
		displayHandles  []string
		audioHandles    []string
		cameraHandles   []string
		ttyHandles      []string
		sensitiveFiles  []string
		memoryMapStatus []string
	)

	for _, fd := range p.FDs {
		target := fd.Target
		switch {
		case strings.HasPrefix(target, "socket:"):
			networkSockets = append(networkSockets, target)
		case strings.Contains(target, "/tmp/.X11-unix") || strings.Contains(target, "wayland-"):
			displayHandles = append(displayHandles, target)
		case strings.HasPrefix(target, "/dev/snd") || strings.HasPrefix(target, "/dev/audio"):
			audioHandles = append(audioHandles, target)
		case strings.HasPrefix(target, "/dev/video"):
			cameraHandles = append(cameraHandles, target)
		case strings.HasPrefix(target, "/dev/tty") || strings.HasPrefix(target, "/dev/pts"):
			ttyHandles = append(ttyHandles, target)
		case isSensitivePath(target):
			sensitiveFiles = append(sensitiveFiles, target)
		}

		if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "/dev/input/event") {
			readFiles = append(readFiles, target)
			if fd.Mode == "write" || fd.Mode == "read/write" {
				writeFiles = append(writeFiles, target)
			}
		}
	}

	if fileReadable(fmt.Sprintf("/proc/%d/maps", p.PID)) {
		memoryMapStatus = append(memoryMapStatus, fmt.Sprintf("/proc/%d/maps", p.PID))
	}

	return []AccessFinding{
		{
			Name:        "Tastatureingaben",
			Description: "/dev/input/event Handles",
			Active:      len(p.EventFiles) > 0,
			Severity:    "WARN",
			Examples:    p.EventFiles,
		},
		{
			Name:        "Netzwerk",
			Description: "offene Socket-Handles",
			Active:      len(networkSockets) > 0,
			Severity:    "WARN",
			Examples:    networkSockets,
		},
		{
			Name:        "Dateien lesen",
			Description: "geoeffnete Dateipfade",
			Active:      len(readFiles) > 0,
			Severity:    "INFO",
			Examples:    compactStrings(readFiles),
		},
		{
			Name:        "Dateien schreiben",
			Description: "FDs mit Schreibrechten",
			Active:      len(writeFiles) > 0,
			Severity:    "WARN",
			Examples:    compactStrings(writeFiles),
		},
		{
			Name:        "Display/Clipboard",
			Description: "X11/Wayland Handles",
			Active:      len(displayHandles) > 0,
			Severity:    "WARN",
			Examples:    displayHandles,
		},
		{
			Name:        "Audio",
			Description: "/dev/snd oder /dev/audio",
			Active:      len(audioHandles) > 0,
			Severity:    "WARN",
			Examples:    audioHandles,
		},
		{
			Name:        "Kamera",
			Description: "/dev/video Handles",
			Active:      len(cameraHandles) > 0,
			Severity:    "WARN",
			Examples:    cameraHandles,
		},
		{
			Name:        "Terminal",
			Description: "TTY/PTY Handles",
			Active:      len(ttyHandles) > 0,
			Severity:    "INFO",
			Examples:    ttyHandles,
		},
		{
			Name:        "Sensible Dateien",
			Description: "SSH, Browser- oder Secret-Pfade",
			Active:      len(sensitiveFiles) > 0,
			Severity:    "WARN",
			Examples:    compactStrings(sensitiveFiles),
		},
		{
			Name:        "Memory Maps",
			Description: "Prozess-Mappings lesbar",
			Active:      len(memoryMapStatus) > 0,
			Severity:    "INFO",
			Examples:    memoryMapStatus,
		},
	}
}

func riskScore(accesses []AccessFinding) int {
	score := 0
	for _, access := range accesses {
		if !access.Active {
			continue
		}
		switch access.Severity {
		case "WARN":
			score += 20
		default:
			score += 7
		}
	}
	return min(score, 99)
}

func isSensitivePath(path string) bool {
	p := strings.ToLower(path)
	sensitiveParts := []string{
		"/.ssh/",
		"/.gnupg/",
		"/keyring",
		"/secrets",
		"/password",
		"/cookies",
		"/login data",
		"/firefox/",
		"/chromium/",
		"/google-chrome/",
	}
	for _, part := range sensitiveParts {
		if strings.Contains(p, part) {
			return true
		}
	}
	return false
}

func fileReadable(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}

func compactStrings(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func uidString(uids []uint32) string {
	if len(uids) == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(uids[0]), 10)
}

func fallback(value, fallbackValue string) string {
	if strings.TrimSpace(value) == "" {
		return fallbackValue
	}
	return value
}

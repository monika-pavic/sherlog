package core

import (
	"sort"
	"strconv"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/kernel"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/process"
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
	RiskPoints  int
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
	info := process.NewProcessInfo(int32(result.PID), result.EventFiles)
	fileAccess := files.AnalyzeProcess(result.PID)
	networkAccess := network.AnalyzeProcess(result.PID)
	kernelAccess := kernel.AnalyzeProcess(result.PID)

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
		FDs:        buildDescriptors(fileAccess, networkAccess),
	}
	p.Accesses = buildAccessList(p, fileAccess, networkAccess, kernelAccess)
	p.RiskScore = riskScore(p.Accesses)
	return p
}

func buildDescriptors(fileAccess files.FileAccess, networkAccess network.SocketAccess) []FileDescriptor {
	result := make([]FileDescriptor, 0, len(fileAccess.OpenFiles)+len(networkAccess.Sockets))
	for _, descriptor := range fileAccess.OpenFiles {
		result = append(result, FileDescriptor{
			Target: descriptor.Target,
			Mode:   descriptor.Mode,
		})
	}
	for _, socket := range networkAccess.Sockets {
		result = append(result, FileDescriptor{
			Target: socket,
			Mode:   "socket",
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Target < result[j].Target
	})
	return result
}

func buildAccessList(
	p SuspiciousProcess,
	fileAccess files.FileAccess,
	networkAccess network.SocketAccess,
	kernelAccess kernel.KernelAccess,
) []AccessFinding {
	return []AccessFinding{
		{
			Name:        "Tastatureingaben",
			Description: "/dev/input/event Handles",
			Active:      len(p.EventFiles) > 0,
			Severity:    "WARN",
			RiskPoints:  10,
			Examples:    p.EventFiles,
		},
		{
			Name:        "Netzwerk",
			Description: "offene Socket-Handles",
			Active:      len(networkAccess.Sockets) > 0,
			Severity:    "WARN",
			RiskPoints:  8,
			Examples:    networkAccess.Sockets,
		},
		{
			Name:        "Dateien lesen",
			Description: "geoeffnete Dateipfade",
			Active:      len(fileAccess.ReadFiles) > 0,
			Severity:    "INFO",
			RiskPoints:  2,
			Examples:    fileAccess.ReadFiles,
		},
		{
			Name:        "Dateien schreiben",
			Description: "FDs mit Schreibrechten",
			Active:      len(fileAccess.WriteFiles) > 0,
			Severity:    "WARN",
			RiskPoints:  7,
			Examples:    fileAccess.WriteFiles,
		},
		{
			Name:        "Display/Clipboard",
			Description: "X11/Wayland Handles",
			Active:      len(fileAccess.DisplayHandles) > 0,
			Severity:    "WARN",
			RiskPoints:  8,
			Examples:    fileAccess.DisplayHandles,
		},
		{
			Name:        "Audio",
			Description: "/dev/snd oder /dev/audio",
			Active:      len(fileAccess.AudioHandles) > 0,
			Severity:    "WARN",
			RiskPoints:  6,
			Examples:    fileAccess.AudioHandles,
		},
		{
			Name:        "Kamera",
			Description: "/dev/video Handles",
			Active:      len(fileAccess.CameraHandles) > 0,
			Severity:    "WARN",
			RiskPoints:  9,
			Examples:    fileAccess.CameraHandles,
		},
		{
			Name:        "Terminal",
			Description: "TTY/PTY Handles",
			Active:      len(fileAccess.TTYHandles) > 0,
			Severity:    "INFO",
			RiskPoints:  3,
			Examples:    fileAccess.TTYHandles,
		},
		{
			Name:        "Sensible Dateien",
			Description: "SSH, Browser- oder Secret-Pfade",
			Active:      len(fileAccess.SensitiveFiles) > 0,
			Severity:    "WARN",
			RiskPoints:  9,
			Examples:    fileAccess.SensitiveFiles,
		},
		{
			Name:        "Memory Maps",
			Description: "Prozess-Mappings lesbar",
			Active:      len(kernelAccess.MemoryMaps) > 0,
			Severity:    "INFO",
			RiskPoints:  4,
			Examples:    kernelAccess.MemoryMaps,
		},
	}
}

func riskScore(accesses []AccessFinding) int {
	score := 0
	for _, access := range accesses {
		if !access.Active {
			continue
		}
		score += access.RiskPoints
	}
	return min(score, 99)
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

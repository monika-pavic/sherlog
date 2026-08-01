package api

import (
	psutil "github.com/shirou/gopsutil/v4/process"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/detectionSignals"
)

func calculateScore(pc *ProcessCandidate) int {
	return scoreSignals(pc.Signals) +
		scoreDevInput(pc.DevInput) +
		scoreGraphical(pc.Graphical) +
		scoreKernel(pc.Kernel)
}

// MapProcessInfo converts the internal psinfo model into the API DTO.
// The internal model currently exposes Cmd and Uptime, so we map them to
// Cmdline and CreateTime in the API layer.
func MapProcessInfo(info psinfo.ProcessInfo) GeneralProcessInfo {
	return GeneralProcessInfo{
		PID:        int(info.Pid),
		PPID:       int(info.Ppid),
		Name:       info.Name,
		State:      "unknown",
		Cmd:        info.Cmd,
		Cmdline:    info.Cmd,
		CreateTime: info.Uptime,
		BinPath:    info.BinPath,
		UIDs:       append([]uint32(nil), info.Uids...),
		Children:   mapChildProcesses(info.Children),
	}
}

// MapNetworkInformation converts internal network collector output into API DTOs.
func MapNetworkInformation(info network.NetworkInformation) ([]NetworkConnection, []SocketRef) {
	connections := make([]NetworkConnection, 0, len(info.NetworkConnections))
	for _, conn := range info.NetworkConnections {
		connections = append(connections, NetworkConnection{
			PID:        conn.PID,
			LocalAddr:  conn.LocalAddr,
			RemoteAddr: conn.RemoteAddr,
			RemoteDNS:  conn.RemoteDNS,
			Protocol:   conn.Protocol,
			State:      conn.State,
			Inode:      conn.Inode,
		})
	}

	refs := make([]SocketRef, 0, len(info.SocketRefs))
	for _, ref := range info.SocketRefs {
		refs = append(refs, SocketRef{
			PID:   ref.PID,
			Inode: ref.Inode,
		})
	}

	return connections, refs
}

func mapChildProcesses(children *[]*psutil.Process) []ChildProcess {
	if children == nil || len(*children) == 0 {
		return nil
	}

	mapped := make([]ChildProcess, 0, len(*children))
	for _, child := range *children {
		if child == nil {
			continue
		}
		name, err := child.Name()
		if err != nil {
			name = ""
		}
		mapped = append(mapped, ChildProcess{
			PID:  int(child.Pid),
			Name: name,
		})
	}

	return mapped
}

// MapCandidate converts a single internal ICandidate into the API DTO ProcessCandidate.
// This extracts all the evidence (process info, network info, etc.) and maps it to the
// API response structure.
func MapCandidate(candidate candidates.ICandidate) ProcessCandidate {
	pc := ProcessCandidate{
		Type:    string(candidate.GetType()),
		Score:   0, // Score will be calculated separately by calculateScore()
		Process: MapProcessInfo(candidate.GetProcessInformation()),
		Signals: mapSignals(candidate),
	}

	// Map network information into the appropriate evidence type
	netConns, netRefs := MapNetworkInformation(candidate.GetNetworkInformation())

	// Map open files
	openFiles := mapOpenFiles(candidate.GetOpenFileInformation())

	// Populate evidence based on candidate type
	switch candidate.GetType() {
	case candidates.Input:
		pc.DevInput = &DevInputEvidence{
			NetworkConnections: netConns,
			SocketRefs:         netRefs,
			OpenFiles:          openFiles,
		}
	case candidates.Graphical:
		pc.Graphical = &GraphicalEvidence{
			NetworkConnections: netConns,
			SocketRefs:         netRefs,
		}
	case candidates.Kernel:
		pc.Kernel = &KernelEvidence{
			ModuleName:   "test",
			RegisterTime: 0,
		}
	}

	return pc
}

// BuildProcessesResponseFromCandidates converts a list of internal candidates
// into the API response. This is the main entry point for converting real data.
func BuildProcessesResponseFromCandidates(candidateList []candidates.ICandidate) ProcessesResponse {
	resp := ProcessesResponse{
		Candidates: make([]ProcessCandidate, 0, len(candidateList)),
	}

	for _, candidate := range candidateList {
		if candidate == nil {
			continue
		}
		pc := MapCandidate(candidate)
		resp.Candidates = append(resp.Candidates, pc)
	}

	// Calculate scores based on the evidence
	for i := range resp.Candidates {
		resp.Candidates[i].Score = calculateScore(&resp.Candidates[i])
	}

	return resp
}

// mapOpenFiles converts internal file information into API OpenFile DTOs.
func mapOpenFiles(fileInfo files.FileInformation) []OpenFile {
	result := make([]OpenFile, 0, len(fileInfo.OpenFiles))
	for _, file := range fileInfo.OpenFiles {
		result = append(result, OpenFile{
			Path:   file.Path,
			Inode:  file.Inode,
			Access: file.Access,
		})
	}
	return result
}

func hasSignal(signals []SignalFinding, name string) bool {
	for _, signal := range signals {
		if signal.Name == name {
			return true
		}
	}
	return false
}

func scoreSignals(signals []SignalFinding) int {
	if hasSignal(signals, "Keylogger threat") {
		return 40
	}
	return 0
}

func scoreDevInput(devInput *DevInputEvidence) int {
	if devInput == nil {
		return 0
	}

	score := 0
	if len(devInput.NetworkConnections) > 0 {
		score += 30
	}
	for _, openFile := range devInput.OpenFiles {
		if openFile.Access == "write" || openFile.Access == "" {
			score += 20
			break
		}
	}
	if len(devInput.OpenFiles) > 1 {
		score += 20
	}
	return score
}

func scoreGraphical(graphical *GraphicalEvidence) int {
	if graphical != nil && len(graphical.NetworkConnections) > 0 {
		return 30
	}
	return 0
}

func scoreKernel(kernel *KernelEvidence) int {
	if kernel != nil {
		return 100
	}
	return 0
}

func mapSignals(candidate candidates.ICandidate) []SignalFinding {
	findings := detectionSignals.ForCandidate(candidate)
	result := make([]SignalFinding, 0, len(findings))
	for _, finding := range findings {
		result = append(result, SignalFinding{
			Name:     finding.Name,
			Severity: finding.Severity,
			Target:   finding.Target,
			Evidence: append([]string(nil), finding.Evidence...),
		})
	}
	return result
}

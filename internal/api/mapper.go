package api

import (
	"strings"

	psutil "github.com/shirou/gopsutil/v4/process"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
)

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

func MapCandidate(candidate candidates.ICandidate) ProcessCandidate {
	return mapCandidate(candidate, nil)
}

func mapCandidate(candidate candidates.ICandidate, knownBinaryPaths []string) ProcessCandidate {
	processInfo := candidate.GetProcessInformation()
	pc := ProcessCandidate{
		Type:    string(candidate.GetType()),
		Score:   0, // Score will be calculated separately by calculateScore()
		Process: MapProcessInfo(processInfo),
	}

	if isUnknownBinaryPath(processInfo.BinPath, knownBinaryPaths) {
		pc.Signals = append(pc.Signals, SignalFinding{
			Name:     "Unknown binary path",
			Severity: "warn",
			Target:   processInfo.BinPath,
		})
	}

	netConns, netRefs := MapNetworkInformation(candidate.GetNetworkInformation())

	openFiles := mapOpenFiles(candidate.GetOpenFileInformation())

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
		kernelCandidate, ok := candidate.(*candidates.KernelCandidate)
		if !ok {
			break
		}

		moduleInfo := kernelCandidate.GetModuleInformation()

		pc.Kernel = &KernelEvidence{
			ModuleName:   moduleInfo.Name,
			RegisterTime: uint64(moduleInfo.Timestamp),
			ModuleInfo:   &moduleInfo,
		}
	}

	return pc
}

func BuildProcessesResponseFromCandidates(candidateList []candidates.ICandidate) ProcessesResponse {
	resp := ProcessesResponse{
		Candidates: make([]ProcessCandidate, 0, len(candidateList)),
	}

	knownBinaryPaths := collectKnownBinaryPaths(candidateList)
	for _, candidate := range candidateList {
		if candidate == nil {
			continue
		}
		pc := mapCandidate(candidate, knownBinaryPaths)
		resp.Candidates = append(resp.Candidates, pc)
	}

	for i := range resp.Candidates {
		resp.Candidates[i].Score = calculateScore(&resp.Candidates[i])
	}

	return resp
}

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

func calculateScore(candidate *ProcessCandidate) int {
	if candidate == nil {
		return 0
	}

	score := 0

	for _, signal := range candidate.Signals {
		if strings.ToLower(strings.TrimSpace(signal.Name)) == "unknown binary path" {
			score += 10
		}
	}

	if candidate.DevInput != nil {
		if len(candidate.DevInput.OpenFiles) > 0 {
			score += 40
		}
		if len(candidate.DevInput.NetworkConnections) > 0 {
			score += 10
		}
		if len(candidate.DevInput.SocketRefs) > 0 {
			score += 10
		}
		if len(candidate.DevInput.EventFiles) > 0 {
			score += 50
		}
	}

	if candidate.Graphical != nil {
		if candidate.Graphical.X11SocketPath != "" {
			score += 20
		}
		if len(candidate.Graphical.OpenFiles) > 0 {
			score += 10
		}
		if len(candidate.Graphical.NetworkConnections) > 0 {
			score += 10
		}
		if len(candidate.Graphical.SocketRefs) > 0 {
			score += 10
		}
	}

	if candidate.Kernel != nil {
		if strings.TrimSpace(candidate.Kernel.ModuleName) != "" {
			score += 60
		}
		if candidate.Kernel.RegisterTime != 0 {
			score += 10
		}
	}

	return capScore(score)
}

func isUnknownBinaryPath(path string, knownBinaryPaths []string) bool {
	path = strings.TrimSpace(path)
	if path == "" {
		return false
	}

	lowerPath := strings.ToLower(path)
	for _, knownPath := range knownBinaryPaths {
		if lowerPath == strings.ToLower(strings.TrimSpace(knownPath)) {
			return false
		}
	}

	return true
}

func collectKnownBinaryPaths(candidateList []candidates.ICandidate) []string {
	knownBinaryPaths := make([]string, 0, len(candidateList))
	seen := make(map[string]struct{}, len(candidateList))

	for _, candidate := range candidateList {
		if candidate == nil {
			continue
		}
		path := strings.TrimSpace(candidate.GetProcessInformation().BinPath)
		if path == "" {
			continue
		}
		normalizedPath := strings.ToLower(path)
		if _, exists := seen[normalizedPath]; exists {
			continue
		}
		seen[normalizedPath] = struct{}{}
		knownBinaryPaths = append(knownBinaryPaths, normalizedPath)
	}

	return knownBinaryPaths
}

func capScore(score int) int {
	if score > 100 {
		return 100
	}

	if score < 0 {
		return 0
	}

	return score
}

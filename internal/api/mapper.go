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
	return mapCandidateWithScore(candidate, nil, 0)
}

func mapCandidateWithScore(candidate candidates.ICandidate, knownBinaryPaths []string, score int) ProcessCandidate {
	processInfo := candidate.GetProcessInformation()
	pc := ProcessCandidate{
		Type:    string(candidate.GetType()),
		Score:   score,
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
			EventFiles:         inputEventFiles(candidate),
			NetworkConnections: netConns,
			SocketRefs:         netRefs,
			OpenFiles:          openFiles,
		}

	case candidates.Graphical:
		graphicalCandidate, _ := candidate.(*candidates.GraphicalCandidate)
		pc.Graphical = &GraphicalEvidence{
			X11SocketPath:      graphicalSocketPath(graphicalCandidate),
			NetworkConnections: netConns,
			SocketRefs:         netRefs,
			OpenFiles:          openFiles,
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
		pc := mapCandidateWithScore(candidate, knownBinaryPaths, 0)
		resp.Candidates = append(resp.Candidates, pc)
	}

	return resp
}

// BuildProcessesResponseFromCandidatesWithScores builds the response with pre-calculated scores from scoring.go
func BuildProcessesResponseFromCandidatesWithScores(candidateList []candidates.ICandidate, scores []int) ProcessesResponse {
	resp := ProcessesResponse{
		Candidates: make([]ProcessCandidate, 0, len(candidateList)),
	}

	knownBinaryPaths := collectKnownBinaryPaths(candidateList)
	for i, candidate := range candidateList {
		if candidate == nil {
			continue
		}
		score := 0
		if i < len(scores) {
			score = scores[i]
		}
		pc := mapCandidateWithScore(candidate, knownBinaryPaths, score)
		resp.Candidates = append(resp.Candidates, pc)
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

func inputEventFiles(candidate candidates.ICandidate) []string {
	inputCandidate, ok := candidate.(*candidates.InputEventCandidate)
	if !ok || len(inputCandidate.EventFiles) == 0 {
		return nil
	}

	return append([]string(nil), inputCandidate.EventFiles...)
}

func graphicalSocketPath(candidate *candidates.GraphicalCandidate) string {
	if candidate == nil {
		return ""
	}
	return strings.TrimSpace(candidate.X11SocketPath)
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

package tui

import (
	"fmt"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

type detailItem struct {
	label string
	info  string
	paths []string
}

func candidateName(candidate api.ProcessCandidate) string {
	if candidate.Type == api.CandidateTypeKernel && candidate.Kernel != nil {
		if moduleName := strings.TrimSpace(candidate.Kernel.ModuleName); moduleName != "" {
			return moduleName
		}
	}
	return candidate.Process.Name
}

func processDetailLines(candidate api.ProcessCandidate, contentWidth int) []string {
	process := candidate.Process

	gap := 3
	rightWidth := 24
	leftWidth := contentWidth - rightWidth - gap
	if leftWidth < 24 {
		leftWidth = contentWidth
	}

	shortInfoLines := []string{
		fmt.Sprintf("PID:     %d", process.PID),
		fmt.Sprintf("Name:    %s", candidateName(candidate)),
		fmt.Sprintf("Risk:    %d%%", candidate.Score),
	}
	fullWidthLines := []string{}
	fullWidthLines = append(fullWidthLines, formatTextWithLabelInFront("Binary:  ", binaryPath(process.Cmdline), contentWidth)...)
	fullWidthLines = append(fullWidthLines, formatTextWithLabelInFront("Command: ", fallback(process.Cmdline, "no data"), contentWidth)...)
	statusAndTypeLines := []string{
		truncate(fmt.Sprintf("%-7s %d", "PPID:", process.PPID), rightWidth),
		truncate(fmt.Sprintf("%-7s %s", "Status:", fallback(process.State, "unknown")), rightWidth),
		truncate(fmt.Sprintf("%-7s %s", "Type:", fallback(candidate.Type, "unknown")), rightWidth),
	}

	lines := append([]string{}, shortInfoLines...)
	if contentWidth >= 52 {
		for i := range shortInfoLines {
			shortInfoLines[i] = padANSI(shortInfoLines[i], leftWidth)
		}
		combined := joinColumns(strings.Join(shortInfoLines, "\n"), strings.Join(statusAndTypeLines, "\n"), gap)
		lines = strings.Split(combined, "\n")
	} else {
		lines = append(lines, statusAndTypeLines...)
	}
	lines = append(lines, fullWidthLines...)
	lines = append(lines, "")
	lines = append(lines, compactEvidenceLines(candidate, contentWidth)...)
	lines = append(lines, "")

	return lines
}

func compactEvidenceLines(candidate api.ProcessCandidate, width int) []string {
	switch candidate.Type {
	case api.CandidateTypeKernel:
		return compactKernelLines(candidate, width)
	case api.CandidateTypeGraphical:
		return compactGraphicalLines(candidate, width)
	default:
		return compactInputLines(candidate, width)
	}
}

func compactInputLines(candidate api.ProcessCandidate, width int) []string {
	lines := []string{"Input:"}
	if len(candidate.Signals) > 0 {
		lines = append(lines, "Threats:")
		lines = appendCompactPaths(lines, signalPaths(candidate.Signals), width, 2, "keylogger threat")
	}
	lines = appendCompactPaths(lines, candidateEventFiles(candidate), width, 2, "/dev/input/event*")

	files := openFilePaths(candidateOpenFiles(candidate))
	if len(files) > 0 {
		lines = append(lines, "Write Access:")
		lines = appendCompactPaths(lines, files, width, 1, "write-capable files")
	}
	return lines
}

func compactKernelLines(candidate api.ProcessCandidate, width int) []string {
	lines := []string{"Kernel:"}
	return appendCompactPaths(lines, compactKernelPaths(candidate.Kernel), width, 2, "kernel evidence")
}

func compactGraphicalLines(candidate api.ProcessCandidate, width int) []string {
	lines := []string{"Graphical:"}
	return appendCompactPaths(lines, graphicalEvidencePaths(candidate.Graphical), width, 2, "graphical network and socket evidence")
}

func appendCompactPaths(lines []string, paths []string, width int, limit int, fallback string) []string {
	if len(paths) == 0 {
		return append(lines, truncate("  none: "+fallback, width))
	}
	for i, path := range paths {
		if i >= limit {
			break
		}
		lines = append(lines, truncate("  "+path, width))
	}
	return lines
}

func detailItems(candidate api.ProcessCandidate) []detailItem {
	switch candidate.Type {
	case api.CandidateTypeKernel:
		return kernelDetailItems(candidate)
	case api.CandidateTypeGraphical:
		return graphicalDetailItems(candidate)
	default:
		return inputDetailItems(candidate)
	}
}

func inputDetailItems(candidate api.ProcessCandidate) []detailItem {
	items := make([]detailItem, 0, 4)
	if len(candidate.Signals) > 0 {
		items = append(items, detailItem{
			label: "Threats",
			info:  "WARN: findings from live evidence",
			paths: signalPaths(candidate.Signals),
		})
	}
	items = append(items,
		detailItem{
			label: "Input Events",
			info:  "WARN: live /dev/input/event access",
			paths: pathsOrNone(candidateEventFiles(candidate), "/dev/input/event*"),
		},
		detailItem{
			label: "Write Access",
			info:  "WARN: write-capable open files",
			paths: pathsOrNone(openFilePaths(candidateOpenFiles(candidate)), "write-capable files"),
		},
		detailItem{
			label: "Network",
			info:  "INFO: observed network connections",
			paths: pathsOrNone(networkPaths(candidate), "network sockets"),
		},
	)
	return items
}

func signalPaths(signals []api.SignalFinding) []string {
	paths := make([]string, 0, len(signals))
	for _, finding := range signals {
		summary := finding.Name
		if finding.Target != "" {
			summary += " -> " + finding.Target
		}
		if finding.Severity != "" {
			summary = "[" + finding.Severity + "] " + summary
		}
		paths = append(paths, summary)
		for _, evidence := range finding.Evidence {
			paths = append(paths, "  "+evidence)
		}
	}
	return paths
}

func kernelDetailItems(candidate api.ProcessCandidate) []detailItem {
	return []detailItem{
		{
			label: "Kernel Module",
			info:  "WARN: kernel module evidence is active",
			paths: pathsOrNone(kernelModulePaths(candidate.Kernel), "kernel module info"),
		},
		{
			label: "Hook",
			info:  "WARN: kernel hook evidence from the module",
			paths: pathsOrNone(kernelHookPaths(candidate.Kernel), "kernel hook"),
		},
		{
			label: "Memory",
			info:  "INFO: module memory address captured from evidence",
			paths: pathsOrNone(kernelMemoryPaths(candidate.Kernel), "kernel memory address"),
		},
	}
}

func graphicalDetailItems(candidate api.ProcessCandidate) []detailItem {
	return []detailItem{
		{
			label: "Network",
			info:  "INFO: observed graphical network connections",
			paths: pathsOrNone(graphicalNetworkPaths(candidate.Graphical), "network sockets"),
		},
		{
			label: "Socket Refs",
			info:  "INFO: observed graphical socket references",
			paths: pathsOrNone(graphicalSocketPaths(candidate.Graphical), "socket refs"),
		},
		{
			label: "X11 Socket",
			info:  "INFO: X11 socket path captured by the scanner",
			paths: pathsOrNone(graphicalX11Paths(candidate.Graphical), "x11 socket path"),
		},
		{
			label: "Open Files",
			info:  "INFO: open files observed for the graphical process",
			paths: pathsOrNone(graphicalOpenFilePaths(candidate.Graphical), "open files"),
		},
	}
}

func candidateEventFiles(candidate api.ProcessCandidate) []string {
	if candidate.DevInput == nil {
		return nil
	}
	return candidate.DevInput.EventFiles
}

func candidateOpenFiles(candidate api.ProcessCandidate) []api.OpenFile {
	if candidate.DevInput == nil {
		return nil
	}
	return candidate.DevInput.OpenFiles
}

func networkPaths(candidate api.ProcessCandidate) []string {
	connections, _ := candidateNetwork(candidate)
	paths := make([]string, 0, len(connections))
	for _, conn := range connections {
		paths = append(paths, fmt.Sprintf(
			"%s %s -> %s %s %s inode:%d",
			fallback(conn.Protocol, "unknown"),
			fallback(conn.LocalAddr, "no local"),
			fallback(conn.RemoteAddr, "no remote"),
			fallback(conn.RemoteDNS, "unknown"),
			fallback(conn.State, "unknown"),
			conn.Inode,
		))
	}
	return paths
}

func candidateNetwork(candidate api.ProcessCandidate) ([]api.NetworkConnection, []api.SocketRef) {
	var connections []api.NetworkConnection
	var sockets []api.SocketRef
	if candidate.DevInput != nil {
		connections = append(connections, candidate.DevInput.NetworkConnections...)
		sockets = append(sockets, candidate.DevInput.SocketRefs...)
	}
	if candidate.Graphical != nil {
		connections = append(connections, candidate.Graphical.NetworkConnections...)
		sockets = append(sockets, candidate.Graphical.SocketRefs...)
	}
	return connections, sockets
}

func socketPaths(sockets []api.SocketRef) []string {
	paths := make([]string, 0, len(sockets))
	for _, ref := range sockets {
		paths = append(paths, fmt.Sprintf("socket:[%d] pid:%d", ref.Inode, ref.PID))
	}
	return paths
}

func kernelModulePaths(candidate *api.KernelEvidence) []string {
	return nil
}

func kernelHookPaths(candidate *api.KernelEvidence) []string {
	return nil
}

func kernelMemoryPaths(candidate *api.KernelEvidence) []string {
	return nil
}

func compactKernelPaths(candidate *api.KernelEvidence) []string {
	return nil
}

func openFilePaths(files []api.OpenFile) []string {
	paths := make([]string, 0, len(files))
	for _, file := range files {
		access := fallback(file.Access, "unknown")
		if file.Inode == 0 {
			paths = append(paths, fmt.Sprintf("%s %s", access, file.Path))
			continue
		}
		paths = append(paths, fmt.Sprintf("%s %s inode:%d", access, file.Path, file.Inode))
	}
	return paths
}

func graphicalEvidencePaths(candidate *api.GraphicalEvidence) []string {
	if candidate == nil {
		return nil
	}
	if len(candidate.NetworkConnections) == 0 && len(candidate.SocketRefs) == 0 &&
		strings.TrimSpace(candidate.X11SocketPath) == "" && len(candidate.OpenFiles) == 0 {
		return nil
	}

	paths := make([]string, 0)
	paths = append(paths, graphicalNetworkPaths(candidate)...)
	paths = append(paths, graphicalSocketPaths(candidate)...)
	paths = append(paths, graphicalX11Paths(candidate)...)
	paths = append(paths, graphicalOpenFilePaths(candidate)...)
	return paths
}

func graphicalNetworkPaths(candidate *api.GraphicalEvidence) []string {
	if candidate == nil || len(candidate.NetworkConnections) == 0 {
		return nil
	}
	paths := make([]string, 0, len(candidate.NetworkConnections))
	for _, conn := range candidate.NetworkConnections {
		paths = append(paths, fmt.Sprintf(
			"%s %s -> %s %s %s inode:%d",
			fallback(conn.Protocol, "unknown"),
			fallback(conn.LocalAddr, "no local"),
			fallback(conn.RemoteAddr, "no remote"),
			fallback(conn.RemoteDNS, "unknown"),
			fallback(conn.State, "unknown"),
			conn.Inode,
		))
	}
	return paths
}

func graphicalSocketPaths(candidate *api.GraphicalEvidence) []string {
	if candidate == nil || len(candidate.SocketRefs) == 0 {
		return nil
	}
	paths := make([]string, 0, len(candidate.SocketRefs))
	for _, ref := range candidate.SocketRefs {
		paths = append(paths, fmt.Sprintf("socket:[%d] pid:%d", ref.Inode, ref.PID))
	}
	return paths
}

func graphicalX11Paths(candidate *api.GraphicalEvidence) []string {
	if candidate == nil || strings.TrimSpace(candidate.X11SocketPath) == "" {
		return nil
	}
	return []string{candidate.X11SocketPath}
}

func graphicalOpenFilePaths(candidate *api.GraphicalEvidence) []string {
	if candidate == nil || len(candidate.OpenFiles) == 0 {
		return nil
	}
	return openFilePaths(candidate.OpenFiles)
}

func binaryPath(cmdline string) string {
	fields := strings.Fields(cmdline)
	if len(fields) == 0 {
		return "no data"
	}
	return fields[0]
}

func pathsOrNone(paths []string, fallback string) []string {
	if len(paths) == 0 {
		return []string{"no access detected: " + fallback}
	}
	return paths
}

func isOnlyNoAccessPath(paths []string) bool {
	return len(paths) == 1 && strings.HasPrefix(paths[0], "no access detected:")
}

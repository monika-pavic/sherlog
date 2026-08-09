package tui

// Wandelt Prozess- und Funddaten in lesbare Anzeigezeilen um.

import (
	"fmt"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

type warningSection struct {
	label string
	info  string
	paths []string
	warn  bool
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
	fullWidthLines = append(fullWidthLines, formatTextWithLabelInFront("Command: ", textOrDefault(process.Cmdline, "no data"), contentWidth)...)
	statusAndTypeLines := []string{
		truncate(fmt.Sprintf("%-7s %d", "PPID:", process.PPID), rightWidth),
		truncate(fmt.Sprintf("%-7s %s", "Status:", textOrDefault(process.State, "unknown")), rightWidth),
		truncate(fmt.Sprintf("%-7s %s", "Type:", textOrDefault(candidate.Type, "unknown")), rightWidth),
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
	lines := []string{"Kernel Module Info:"}
	return appendKernelModuleInfo(lines, candidate.Kernel, width)
}

func appendKernelModuleInfo(lines []string, candidate *api.KernelEvidence, width int) []string {
	if candidate == nil || candidate.ModuleInfo == nil {
		return append(lines, truncate("  no module info", width))
	}

	info := candidate.ModuleInfo
	lines = append(lines, formatTextWithLabelInFront("  Path: ", textOrDefault(info.Path, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  RefCount: ", fmt.Sprintf("%d", info.RefCount), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Size: ", fmt.Sprintf("%d", info.Size), width)...)
	lines = append(lines, formatTextWithLabelInFront("  InitSize: ", fmt.Sprintf("%d", info.InitSize), width)...)

	if info.Path == "outside /lib/modules" {
		return lines
	}

	lines = append(lines, formatTextWithLabelInFront("  License: ", textOrDefault(info.License, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Author: ", textOrDefault(info.Author, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Description: ", textOrDefault(info.Description, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Version: ", textOrDefault(info.Version, "unknown"), width)...)
	return lines
}

func compactGraphicalLines(candidate api.ProcessCandidate, width int) []string {
	lines := []string{"Graphical:"}
	return appendCompactPaths(lines, graphicalEvidencePaths(candidate.Graphical), width, 2, "graphical network and socket evidence")
}

func appendCompactPaths(lines []string, paths []string, width int, limit int, defaultText string) []string {
	if len(paths) == 0 {
		return append(lines, truncate("  no "+defaultText, width))
	}
	for i, path := range paths {
		if i >= limit {
			break
		}
		lines = append(lines, truncate("  "+path, width))
	}
	return lines
}

func warningSections(candidate api.ProcessCandidate) []warningSection {
	switch candidate.Type {
	case api.CandidateTypeKernel:
		return kernelWarningSections(candidate)
	case api.CandidateTypeGraphical:
		return graphicalWarningSections(candidate)
	default:
		return inputWarningSections(candidate)
	}
}

func inputWarningSections(candidate api.ProcessCandidate) []warningSection {
	sections := make([]warningSection, 0, 4)
	if len(candidate.Signals) > 0 {
		sections = append(sections, warningSection{
			label: "Threats",
			info:  "WARN: findings from live evidence",
			paths: signalPaths(candidate.Signals),
			warn:  true,
		})
	}
	eventFiles := candidateEventFiles(candidate)
	openFiles := openFilePaths(candidateOpenFiles(candidate))
	network := networkPaths(candidate)
	sections = append(sections,
		warningSection{
			label: "Input Events",
			info:  "WARN: live /dev/input/event access",
			paths: pathsOrNone(eventFiles, "/dev/input/event*"),
			warn:  len(eventFiles) > 0,
		},
		warningSection{
			label: "Write Access",
			info:  "WARN: write-capable open files",
			paths: pathsOrNone(openFiles, "write-capable files"),
			warn:  len(openFiles) > 0,
		},
		warningSection{
			label: "Network",
			info:  "INFO: observed network connections",
			paths: pathsOrNone(network, "network sockets"),
			warn:  len(network) > 0,
		},
	)
	return sections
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

func kernelWarningSections(candidate api.ProcessCandidate) []warningSection {
	moduleInfo := candidate.Kernel

	return []warningSection{
		{
			label: "Inside /lib/modules",
			info:  "INFO: kernel module path should be inside /lib/modules",
			paths: pathsOrNone(kernelModuleInfoDetailLines(moduleInfo), "module path"),
			warn:  candidate.Kernel.ModuleInfo.Path == "outside /lib/modules",
		},
		{
			label: "No References",
			info:  "INFO: module reference count should not be zero",
			paths: pathsOrNone(kernelRefCountDetailLines(moduleInfo), "reference count"),
			warn:  moduleInfo.ModuleInfo.RefCount == 0,
		},
		{
			label: "No License",
			info:  "WARN: module license information should be present",
			paths: pathsOrNone(kernelLicenseDetailLines(moduleInfo), "license information"),
			warn:  candidate.Kernel.ModuleInfo.License == "",
		},
	}
}

func kernelModuleInfoDetailLines(candidate *api.KernelEvidence) []string {
	if candidate == nil || candidate.ModuleInfo == nil {
		return nil
	}

	info := candidate.ModuleInfo
	return []string{
		fmt.Sprintf("Path: %s", textOrDefault(info.Path, "unknown")),
	}
}

func kernelRefCountDetailLines(candidate *api.KernelEvidence) []string {
	if candidate == nil || candidate.ModuleInfo == nil {
		return nil
	}

	return []string{
		fmt.Sprintf("RefCount: %d", candidate.ModuleInfo.RefCount),
	}
}

func kernelLicenseDetailLines(candidate *api.KernelEvidence) []string {
	if candidate == nil || candidate.ModuleInfo == nil {
		return nil
	}

	return []string{
		fmt.Sprintf("License: %s", textOrDefault(candidate.ModuleInfo.License, "unknown")),
	}
}

func graphicalWarningSections(candidate api.ProcessCandidate) []warningSection {
	network := graphicalNetworkPaths(candidate.Graphical)
	socketRefs := graphicalSocketPaths(candidate.Graphical)
	x11Paths := graphicalX11Paths(candidate.Graphical)
	openFiles := graphicalOpenFilePaths(candidate.Graphical)
	return []warningSection{
		{
			label: "Network",
			info:  "INFO: observed graphical network connections",
			paths: pathsOrNone(network, "network sockets"),
			warn:  len(network) > 0,
		},
		{
			label: "Socket Refs",
			info:  "INFO: observed graphical socket references",
			paths: pathsOrNone(socketRefs, "socket refs"),
			warn:  len(socketRefs) > 0,
		},
		{
			label: "X11 Socket",
			info:  "INFO: X11 socket path captured by the scanner",
			paths: pathsOrNone(x11Paths, "x11 socket path"),
			warn:  len(x11Paths) > 0,
		},
		{
			label: "Open Files",
			info:  "INFO: open files observed for the graphical process",
			paths: pathsOrNone(openFiles, "open files"),
			warn:  len(openFiles) > 0,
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
	return connectionPaths(candidateNetwork(candidate))
}

func connectionPaths(connections []api.NetworkConnection) []string {
	paths := make([]string, 0, len(connections))
	for _, conn := range connections {
		paths = append(paths, fmt.Sprintf(
			"%s %s -> %s %s %s inode:%d",
			textOrDefault(conn.Protocol, "unknown"),
			textOrDefault(conn.LocalAddr, "no local"),
			textOrDefault(conn.RemoteAddr, "no remote"),
			textOrDefault(conn.RemoteDNS, "unknown"),
			textOrDefault(conn.State, "unknown"),
			conn.Inode,
		))
	}
	return paths
}

func candidateNetwork(candidate api.ProcessCandidate) []api.NetworkConnection {
	var connections []api.NetworkConnection
	if candidate.DevInput != nil {
		connections = append(connections, candidate.DevInput.NetworkConnections...)
	}
	if candidate.Graphical != nil {
		connections = append(connections, candidate.Graphical.NetworkConnections...)
	}
	return connections
}

func openFilePaths(files []api.OpenFile) []string {
	paths := make([]string, 0, len(files))
	for _, file := range files {
		access := textOrDefault(file.Access, "unknown")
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
	return connectionPaths(candidate.NetworkConnections)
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

func pathsOrNone(paths []string, defaultText string) []string {
	if len(paths) == 0 {
		return []string{"no access detected: " + defaultText}
	}
	return paths
}

func isOnlyNoAccessPath(paths []string) bool {
	return len(paths) == 1 && strings.HasPrefix(paths[0], "no access detected:")
}

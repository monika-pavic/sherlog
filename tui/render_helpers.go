package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

var (
	borderStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("45"))
	titleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true)
	headerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("25")).Bold(true)
	warnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	okStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	infoStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("229"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

const maxPathsPerItem = 3

const minProcessNameWidth = 12

func processRow(candidate api.ProcessCandidate, selected bool, width int) string {
	process := candidate.Process
	name := candidateName(candidate)
	typeText := fallback(candidate.Type, "unknown")
	prefix := "  "
	if selected {
		prefix = "> "
	}

	showRiskBar := processRiskBarFits(width)
	currentRiskWidth := 4
	if showRiskBar {
		currentRiskWidth = riskWidth
	}
	nameWidth := max(1, width-len(prefix)-pidWidth-typeWidth-currentRiskWidth-3)
	left := fmt.Sprintf(
		"%s%-*d %-*s %-*s ",
		prefix,
		pidWidth,
		process.PID,
		typeWidth,
		truncate(typeText, typeWidth),
		nameWidth,
		truncate(name, nameWidth),
	)
	score := fmt.Sprintf("%3d%%", candidate.Score)
	risk := riskStyle(candidate.Score, selected).Render(score)
	if showRiskBar {
		riskGap := " "
		if selected {
			riskGap = selectedStyle.Render(riskGap)
		}
		risk += riskGap + processRiskBar(candidate.Score, scoreBarSize, selected)
	}

	if selected {
		return selectedStyle.Render(left) + risk
	}
	return left + risk
}

func processHeader(width int) string {
	currentRiskWidth := 4
	if processRiskBarFits(width) {
		currentRiskWidth = riskWidth
	}
	nameWidth := max(1, width-2-pidWidth-typeWidth-currentRiskWidth-3)
	return truncate(fmt.Sprintf("  %-*s %-*s %-*s Risk", pidWidth, "PID", typeWidth, "Type", nameWidth, "Name"), width)
}

func processRiskBarFits(width int) bool {
	fixedWidth := 2 + pidWidth + typeWidth + riskWidth + 3
	return width >= fixedWidth+minProcessNameWidth
}

func detailHeaderLine(candidate api.ProcessCandidate, width int) string {
	process := candidate.Process
	nameWidth := max(12, width-scoreBarSize-25)
	left := fmt.Sprintf("  %-7d %-*s ", process.PID, nameWidth, truncate(candidateName(candidate), nameWidth))
	score := fmt.Sprintf("%3d%%", candidate.Score)
	line := headerStyle.Render(left) +
		riskStyle(candidate.Score, false).Bold(true).Render(score) +
		headerStyle.Render(" ") +
		processRiskBar(candidate.Score, scoreBarSize, false)
	return padANSI(line, width)
}

func candidateName(candidate api.ProcessCandidate) string {
	if candidate.Type == api.CandidateTypeKernel && candidate.Kernel != nil {
		if moduleName := strings.TrimSpace(candidate.Kernel.ModuleName); moduleName != "" {
			return moduleName
		}
	}
	return candidate.Process.Name
}

func accessHeaderLine(item detailItem, width int) string {
	icon := okStyle.Render("+")
	labelStyle := okStyle
	if len(item.paths) > 0 && !isOnlyNoAccessPath(item.paths) {
		icon = warnStyle.Render("!")
		labelStyle = warnStyle
	}
	labelWidth := max(10, width-4)
	label := labelStyle.Render(truncate(item.label, labelWidth))
	return padANSI(fmt.Sprintf("%s %s", icon, label), width)
}

func appendDetailItems(lines []string, items []detailItem, width int) []string {
	return appendDetailItemsWithLimit(lines, items, width, maxPathsPerItem)
}

func appendAllDetailItems(lines []string, items []detailItem, width int) []string {
	return appendDetailItemsWithLimit(lines, items, width, -1)
}

func appendDetailItemsWithLimit(lines []string, items []detailItem, width int, limit int) []string {
	for _, item := range items {
		lines = append(lines, accessHeaderLine(item, width))
		if strings.TrimSpace(item.info) != "" {
			for _, line := range formatTextWithLabelInFront("  ", item.info, width) {
				lines = append(lines, infoStyle.Render(line))
			}
		}

		pathLimit := len(item.paths)
		if limit >= 0 {
			pathLimit = min(limit, pathLimit)
		}
		for i := 0; i < pathLimit; i++ {
			for _, line := range formatTextWithLabelInFront("  ", item.paths[i], width) {
				lines = append(lines, line)
			}
		}
		if len(item.paths) > pathLimit {
			lines = append(lines, infoStyle.Render(fmt.Sprintf("  ... +%d more", len(item.paths)-pathLimit)))
		}
		lines = append(lines, "")
	}
	return lines
}

func (m Model) statusLine(width int) string {
	state := m.status
	if state == "" {
		state = "offline"
	}
	if !m.lastUpdate.IsZero() {
		state = fmt.Sprintf("%s  updated: %s", state, m.lastUpdate.Format("15:04:05"))
	}
	if m.connected {
		state = "connected  " + state
	}

	plainWhitelist := fmt.Sprintf("Whitelist: %d", len(m.whitelistEntries))
	whitelistText := plainWhitelist
	if maxScore, hasRisk := m.maxWhitelistRisk(); hasRisk {
		whitelistText = riskStyle(maxScore, false).Render(plainWhitelist)
	}

	leftText := truncate(state, width)
	spacing := width - len([]rune(leftText)) - len([]rune(plainWhitelist))
	if spacing < 1 {
		return helpStyle.Render(leftText)
	}
	return helpStyle.Render(leftText) + strings.Repeat(" ", spacing) + whitelistText
}

func (m Model) maxWhitelistRisk() (int, bool) {
	highest := -1
	for _, name := range m.whitelistEntries {
		for _, c := range m.allCandidates {
			if candidateName(c) == name && c.Score > highest {
				highest = c.Score
			}
		}
	}
	if highest < 0 {
		return 0, false
	}
	return highest, true
}

func scoreWarningBanner(score int, width int) string {
	label := scoreWarningLabel(score)
	if width <= len([]rune(label))+2 {
		return riskStyle(score, false).Bold(true).Render(truncate(label, width))
	}

	dashCount := width - len([]rune(label)) - 2
	left := dashCount / 2
	right := dashCount - left
	line := strings.Repeat("-", left) + " " + label + " " + strings.Repeat("-", right)
	return riskStyle(score, false).Bold(true).Render(line)
}

func scoreWarningLabel(score int) string {
	switch {
	case score < 10:
		return "No Findings"
	case score < 33:
		return "Low Findings"
	case score < 67:
		return "Moderate Findings"
	case score < 90:
		return "High Findings"
	default:
		return "Critical Findings"
	}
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
	lines = append(lines, formatTextWithLabelInFront("  Path: ", fallback(info.Path, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  RefCount: ", fmt.Sprintf("%d", info.RefCount), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Licence: ", fallback(info.License, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Author: ", fallback(info.Author, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Description: ", fallback(info.Description, "unknown"), width)...)
	lines = append(lines, formatTextWithLabelInFront("  Version: ", fallback(info.Version, "unknown"), width)...)
	return lines
}

func compactGraphicalLines(candidate api.ProcessCandidate, width int) []string {
	lines := []string{"Graphical:"}
	return appendCompactPaths(lines, graphicalEvidencePaths(candidate.Graphical), width, 2, "graphical network and socket evidence")
}

func appendCompactPaths(lines []string, paths []string, width int, limit int, fallback string) []string {
	if len(paths) == 0 {
		return append(lines, truncate("  no "+fallback, width))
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

func processRiskBar(score int, width int, selected bool) string {
	score = clamp(score, 0, 100)
	filled := score * width / 100
	bar := "[" + strings.Repeat("=", filled) + strings.Repeat("-", width-filled) + "]"
	return riskStyle(score, selected).Render(bar)
}

func riskStyle(score int, selected bool) lipgloss.Style {
	style := lipgloss.NewStyle()
	switch {
	case score < 10:
		style = style.Foreground(lipgloss.Color("42"))
	case score < 33:
		style = style.Foreground(lipgloss.Color("226"))
	case score < 67:
		style = style.Foreground(lipgloss.Color("214"))
	default:
		style = style.Foreground(lipgloss.Color("196"))
	}
	if selected {
		style = style.Background(lipgloss.Color("25")).Bold(true)
	}
	return style
}

func overflowLines(lines []string, scroll int, height int, width int) []string {
	if height <= 0 {
		return nil
	}
	lines = fitLines(lines, width)
	if len(lines) <= height && scroll <= 0 {
		return lines
	}
	if height == 1 {
		return []string{padRight("  ...", width)}
	}

	scroll = clamp(scroll, 0, maxDetailScroll(len(lines), height))
	visible := make([]string, 0, height)

	remaining := height
	if scroll > 0 {
		visible = append(visible, padRight("  ...", width))
		remaining--
	}

	hasBelow := scroll+remaining < len(lines)
	if hasBelow && remaining > 0 {
		remaining--
	}

	for i := 0; i < remaining; i++ {
		index := scroll + i
		if index >= len(lines) {
			break
		}
		visible = append(visible, lines[index])
	}
	if hasBelow {
		visible = append(visible, padRight("  ...", width))
	}
	return visible
}

func maxDetailScroll(lineCount int, height int) int {
	if height <= 0 || lineCount <= height {
		return 0
	}
	if height == 1 {
		return lineCount - 1
	}
	return max(0, lineCount-(height-1))
}

func renderBox(title string, width int, height int, lines []string) string {
	return renderBoxWithScroll(title, width, height, lines, 0)
}

func renderBoxWithScroll(title string, width int, height int, lines []string, scroll int) string {
	return renderBoxWithRightTitleAndScroll(title, "", width, height, lines, scroll)
}

func renderBoxWithRightTitle(title string, rightTitle string, width int, height int, lines []string) string {
	return renderBoxWithRightTitleAndScroll(title, rightTitle, width, height, lines, 0)
}

func renderBoxWithRightTitleAndScroll(title string, rightTitle string, width int, height int, lines []string, scroll int) string {
	contentWidth := width - 4
	contentHeight := max(0, height-2)
	lines = overflowLines(lines, scroll, contentHeight, contentWidth)
	rendered := make([]string, 0, height)
	rendered = append(rendered, borderStyle.Render(boxTopWithRightTitle(title, rightTitle, width)))
	for i := 0; i < contentHeight; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		rendered = append(rendered, boxLine(line, contentWidth))
	}
	rendered = append(rendered, borderStyle.Render(boxBottom(width)))
	return strings.Join(rendered, "\n")
}

func boxTopWithRightTitle(title string, rightTitle string, width int) string {
	if strings.TrimSpace(rightTitle) == "" {
		return boxTop(title, width)
	}

	innerWidth := width - 2
	left := " " + title + " "
	right := " " + rightTitle + " -"
	fill := strings.Repeat("-", max(0, innerWidth-len([]rune(left))-len([]rune(right))))
	return "+" + left + fill + right + "+"
}

func boxTop(title string, width int) string {
	available := width - 4
	if strings.TrimSpace(title) != "" {
		title = truncate(" "+title+" ", available)
		return "+" + title + strings.Repeat("-", max(0, width-2-len([]rune(title)))) + "+"
	}
	return boxBottom(width)
}

func boxBottom(width int) string {
	return "+" + strings.Repeat("-", max(0, width-2)) + "+"
}

func boxLine(line string, width int) string {
	return borderStyle.Render("| ") + padANSI(fitLine(line, width), width) + borderStyle.Render(" |")
}

func joinColumns(left string, right string, gap int) string {
	leftLines := strings.Split(left, "\n")
	rightLines := strings.Split(right, "\n")
	height := max(len(leftLines), len(rightLines))
	output := make([]string, 0, height)
	leftWidth := maxRenderedWidth(leftLines)
	spacer := strings.Repeat(" ", gap)
	for i := 0; i < height; i++ {
		l := ""
		r := ""
		if i < len(leftLines) {
			l = leftLines[i]
		}
		if i < len(rightLines) {
			r = rightLines[i]
		}
		output = append(output, padANSI(l, leftWidth)+spacer+r)
	}
	return strings.Join(output, "\n")
}

func stackBlocks(blocks ...string) string {
	return strings.Join(blocks, "\n")
}

func maxRenderedWidth(lines []string) int {
	width := 0
	for _, line := range lines {
		width = max(width, lipgloss.Width(line))
	}
	return width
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

func padRight(value string, width int) string {
	value = truncate(value, width)
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}

func padANSI(value string, width int) string {
	value = fitLine(value, width)
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}

func fallback(value string, empty string) string {
	if strings.TrimSpace(value) == "" {
		return empty
	}
	return value
}

func truncate(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(value) <= width {
		return value
	}
	tail := strings.Repeat(".", min(3, width))
	return ansi.Truncate(value, width, tail)
}

func fitLines(lines []string, width int) []string {
	fit := make([]string, len(lines))
	for i, line := range lines {
		fit[i] = fitLine(line, width)
	}
	return fit
}

func fitLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	return truncate(line, width)
}

func wrapText(value string, width int) []string {
	if width <= 0 {
		return nil
	}
	if value == "" {
		return []string{""}
	}

	wrapped := make([]string, 0)
	for _, rawLine := range strings.Split(value, "\n") {
		runes := []rune(rawLine)
		if len(runes) == 0 {
			wrapped = append(wrapped, "")
			continue
		}
		for len(runes) > width {
			wrapped = append(wrapped, string(runes[:width]))
			runes = runes[width:]
		}
		wrapped = append(wrapped, string(runes))
	}

	return wrapped
}

func formatTextWithLabelInFront(prefix string, value string, width int) []string {
	prefixWidth := len([]rune(prefix))
	if width <= prefixWidth {
		return []string{truncate(prefix+value, width)}
	}

	wrapped := wrapText(value, width-prefixWidth)
	if len(wrapped) == 0 {
		return []string{prefix}
	}

	result := make([]string, 0, len(wrapped))
	indent := strings.Repeat(" ", prefixWidth)
	for i, line := range wrapped {
		if i == 0 {
			result = append(result, prefix+line)
			continue
		}
		result = append(result, indent+line)
	}
	return result
}

func clamp(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func riskTip(score int, candidateType string) string {
	switch candidateType {
	case "input":
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Check which /dev/input files are open; whitelist (l) if known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the binary path and confirm this process should read raw keyboard/mouse input."
		default:
			return "Tip: High risk. This process is actively reading input events - investigate immediately before deciding whether to terminate it."
		}
	case "graphical":
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Check the X11 socket connection; whitelist (l) if known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the binary path and confirm this process should connect to the X11 display."
		default:
			return "Tip: High risk. This process is connected to the X11 socket without an associated window - investigate immediately before deciding whether to terminate it."
		}
	case "kernel":
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Check which kernel module was loaded; whitelist (l) if known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the kernel module name and confirm you installed it intentionally."
		default:
			return "Tip: High risk. An unrecognized kernel module is hooking keyboard events - investigate immediately before deciding whether to remove it (rmmod)."
		}
	default:
		switch {
		case score < 10:
			return "Tip: Low risk. Keep monitoring, no action needed."
		case score < 33:
			return "Tip: Moderate risk. Whitelist (l) if this process is known-safe."
		case score < 67:
			return "Tip: Elevated risk. Verify the binary path before proceeding."
		default:
			return "Tip: High risk. Investigate immediately."
		}
	}
}

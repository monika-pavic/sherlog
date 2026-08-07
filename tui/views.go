package tui

import (
	"fmt"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

var Navigationtext = "Up/Down Select  Enter/Right Access  d Details  l Add  w Whitelist  q Quit"
var WhitelistText = "Up/Down Select  r Remove from Whitelist  w Close  q Quit"

func (m Model) renderMainView(width int) string {
	if len(m.candidates) == 0 {
		return m.renderEmptyMainView(width)
	}

	usableHeight := max(1, m.height-2)
	if usableHeight <= 2 {
		return m.renderTitleOnlyMainView(width)
	}
	if usableHeight < 9 {
		return m.renderFocusedMainView(width, usableHeight)
	}

	if width < 104 {
		return m.renderNarrowMainView(width, usableHeight)
	}

	gap := 1
	leftWidth := width/2 - gap
	rightWidth := width - leftWidth - gap
	processHeight := max(7, usableHeight/2)
	detailHeight := max(7, usableHeight-processHeight)
	if processHeight+detailHeight > usableHeight {
		detailHeight = max(1, usableHeight-processHeight)
	}

	left := stackBlocks(
		m.renderProcessList(leftWidth, processHeight),
		m.renderProcessDetails(leftWidth, detailHeight),
	)
	right := m.renderAccessPanel(rightWidth, usableHeight)
	body := joinColumns(left, right, gap)
	status := m.statusLine(width)
	help := helpStyle.Render(Navigationtext)
	return body + "\n" + status + "\n" + help
}

func (m Model) renderFocusedMainView(width int, usableHeight int) string {
	candidate := m.selectedCandidate()
	detailHeight := max(4, usableHeight-3)

	parts := []string{
		truncate(titleStyle.Render("Selected Process"), width),
		truncate(processRow(candidate, true, width), width),
		m.renderProcessDetails(width, detailHeight),
		truncate(scoreWarningBanner(candidate.Score, width), width),
		m.statusLine(width),
		helpStyle.Render(Navigationtext),
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderTitleOnlyMainView(width int) string {
	titleLine := strings.Join([]string{
		"Suspicious Processes",
		"Details",
		"Critical Warning",
	}, " | ")
	return strings.Join([]string{
		truncate(titleStyle.Render(titleLine), width),
		m.statusLine(width),
		helpStyle.Render(Navigationtext),
	}, "\n")
}

func (m Model) renderEmptyMainView(width int) string {
	lines := []string{
		truncate(titleStyle.Render("Suspicious Processes"), width),
		truncate(infoStyle.Render("No candidates yet"), width),
		truncate(infoStyle.Render("Waiting for sherlog-core data over the unix socket"), width),
		m.statusLine(width),
		helpStyle.Render(Navigationtext),
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderNarrowMainView(width int, usableHeight int) string {
	processHeight := max(5, usableHeight/3)
	detailHeight := max(5, usableHeight/3)
	accessHeight := max(5, usableHeight-processHeight-detailHeight)
	parts := []string{
		m.renderProcessList(width, processHeight),
		m.renderProcessDetails(width, detailHeight),
		m.renderAccessPanel(width, accessHeight),
		m.statusLine(width),
		helpStyle.Render(Navigationtext),
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderDetailViewForWarnings(width int) string {
	contentWidth := width - 4
	contentHeight := max(0, m.height-8)
	lines := overflowLines(m.detailLines(contentWidth), m.detailScroll, contentHeight, contentWidth)

	panel := m.renderDetailBox(width, m.height-2, lines)
	return m.renderFullScreenPanel(width, panel, "Up/Down Scroll  Delete/Left Back  Esc Home  q Quit")
}

func (m Model) renderFullProcessDetailsView(width int) string {
	panel := m.renderProcessDetailsWithScroll(width, m.height-2, m.detailScroll)
	return m.renderFullScreenPanel(width, panel, "Up/Down Scroll  d Close  Delete/Left Back  Esc Home  q Quit")
}

func (m Model) renderFullScreenPanel(width int, panel string, helpText string) string {
	return strings.Join([]string{
		panel,
		m.statusLine(width),
		helpStyle.Render(helpText),
	}, "\n")
}

func (m Model) renderDetailBox(width int, height int, lines []string) string {
	candidate := m.selectedCandidate()
	contentWidth := width - 4
	header := detailHeaderLine(candidate, contentWidth)
	warning := scoreWarningBanner(candidate.Score, contentWidth)
	separator := borderStyle.Render(strings.Repeat("-", max(0, contentWidth)))
	contentHeight := max(0, height-6)
	lines = overflowLines(lines, 0, contentHeight, contentWidth)

	rendered := make([]string, 0, height)
	rendered = append(rendered, borderStyle.Render(boxTop("Critical Warning", width)))
	rendered = append(rendered, boxLine(warning, contentWidth))
	rendered = append(rendered, boxLine("", contentWidth))
	rendered = append(rendered, boxLine(header, contentWidth))
	rendered = append(rendered, boxLine(separator, contentWidth))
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

func (m Model) renderProcessList(width int, height int) string {
	return renderCandidateList(
		"Suspicious Processes",
		m.candidates,
		m.selected,
		m.scroll,
		width,
		height,
	)
}

func renderCandidateList(title string, candidates []api.ProcessCandidate, selected int, scroll int, width int, height int) string {
	contentWidth := width - 4
	lines := []string{headerStyle.Render(processHeader(contentWidth))}

	dataRows := visibleCandidateRows(height, scroll, len(candidates))
	topDots := scroll > 0
	bottomDots := scroll+dataRows < len(candidates)

	start := scroll
	if start < 0 {
		start = 0
	}
	if start > len(candidates) {
		start = len(candidates)
	}
	end := min(len(candidates), start+dataRows)

	if topDots {
		lines = append(lines, padRight("  ...", contentWidth))
	}
	for index := start; index < end; index++ {
		lines = append(lines, processRow(candidates[index], index == selected, contentWidth))
	}
	if bottomDots {
		lines = append(lines, padRight("  ...", contentWidth))
	}

	return renderBoxWithRightTitle(title, candidatePositionTitle(selected, len(candidates)), width, height, lines)
}

func visibleCandidateRows(height int, scroll int, total int) int {
	dataRows := max(0, height-3)
	if scroll > 0 {
		dataRows--
	}
	if scroll+dataRows < total {
		dataRows--
	}
	if dataRows < 1 && total > 0 {
		return 1
	}
	return max(0, dataRows)
}

func (m Model) renderProcessDetails(width int, height int) string {
	return m.renderProcessDetailsWithScroll(width, height, 0)
}

func (m Model) renderProcessDetailsWithScroll(width int, height int, scroll int) string {
	candidate := m.selectedCandidate()
	contentWidth := width - 4
	lines := processDetailLines(candidate, contentWidth)
	return renderBoxWithScroll("Details", width, height, lines, scroll)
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

func (m Model) renderAccessPanel(width int, height int) string {
	candidate := m.selectedCandidate()
	lines := []string{
		scoreWarningBanner(candidate.Score, width-4),
		"",
	}
	lines = appendDetailItems(lines, detailItems(candidate), width-4)
	lines = append(lines, "")
	for _, tipLine := range wrapText(riskTip(candidate.Score, candidate.Type), width-4) {
		lines = append(lines, riskStyle(candidate.Score, false).Render(tipLine))
	}

	return renderBox("Critical Warning", width, height, lines)
}

func candidatePositionTitle(selected int, total int) string {
	if total == 0 {
		return "0 of 0"
	}
	return fmt.Sprintf("%d of %d", selected+1, total)
}

func (m Model) renderWhitelistView(width int) string {
	usableHeight := max(1, m.height-2)
	candidates := m.whitelistedCandidates()
	box := renderCandidateList(
		"Whitelist",
		candidates,
		m.whitelistSelected,
		m.whitelistScroll,
		width,
		usableHeight,
	)
	help := helpStyle.Render(WhitelistText)
	return box + "\n" + m.statusLine(width) + "\n" + help
}

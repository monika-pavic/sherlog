package tui

import (
	"fmt"
	"strings"
)

var Navigationtext = "Up/Down Select  Enter/Right Access  Esc Home  l Whitelist  w Open Whitelist  q Quit"
var WhitelistText = "Up/Down Select  l Whitelist  w Whitelist-View  Esc Home  d Remove from Whitelist  q Quit"

func (m Model) renderMainView(width int) string {
	if len(m.candidates) == 0 {
		return m.renderEmptyMainView(width)
	}

	contentHeight := max(1, m.height-2)
	helpHeight := 1
	usableHeight := max(1, contentHeight-helpHeight)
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
	help := helpStyle.Render("Up/Down Select  Enter/Right Access  Esc Home  q Quit")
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
		helpStyle.Render("Up/Down Select  Enter/Right Access  Esc Home  q Quit"),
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
		helpStyle.Render("Waiting for live data  q Quit"),
	}, "\n")
}

func (m Model) renderEmptyMainView(width int) string {
	lines := []string{
		truncate(titleStyle.Render("Suspicious Processes"), width),
		truncate(infoStyle.Render("No candidates yet"), width),
		truncate(infoStyle.Render("Waiting for sherlog-core data over the unix socket"), width),
		m.statusLine(width),
		helpStyle.Render("Up/Down Select  Enter/Right Access  Esc Home  q Quit"),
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
		helpStyle.Render("Up/Down Select  Enter/Right Access  Esc Home  q Quit"),
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderDetailViewForWarnings(width int) string {
	contentWidth := width - 4
	contentHeight := max(0, m.height-8)
	lines := overflowLines(m.detailLines(contentWidth), m.detailScroll, contentHeight, contentWidth)

	return strings.Join([]string{
		m.renderDetailBox(width, m.height-2, lines),
		m.statusLine(width),
		helpStyle.Render("Up/Down Scroll  Delete/Left Back  Esc Home  q Quit"),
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
	rendered = append(rendered, borderStyle.Render(boxTop("", width)))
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
	contentHeight := max(0, height-2)
	contentWidth := width - 4
	lines := []string{headerStyle.Render(processHeader(contentWidth))}

	dataRows := max(0, contentHeight-1)
	topDots := m.scroll > 0
	if topDots {
		dataRows--
	}
	bottomDots := m.scroll+dataRows < len(m.candidates)
	if bottomDots {
		dataRows--
	}
	if dataRows < 1 && len(m.candidates) > 0 {
		dataRows = 1
	}

	start := m.scroll
	if start < 0 {
		start = 0
	}
	if start > len(m.candidates) {
		start = len(m.candidates)
	}
	end := min(len(m.candidates), start+dataRows)

	if topDots {
		lines = append(lines, padRight("  ...", contentWidth))
	}
	for index := start; index < end; index++ {
		lines = append(lines, processRow(m.candidates[index], index == m.selected, contentWidth))
	}
	if bottomDots {
		lines = append(lines, padRight("  ...", contentWidth))
	}

	return renderBoxWithRightTitle("Suspicious Processes", m.processPositionTitle(), width, height, lines)
}

func (m Model) renderProcessDetails(width int, height int) string {
	candidate := m.selectedCandidate()
	process := candidate.Process
	contentWidth := width - 4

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

	lines = append(lines, fullWidthLines...)
	lines = append(lines, "")
	lines = append(lines, compactEvidenceLines(candidate, contentWidth)...)
	lines = append(lines, "")

	return renderBox("Details", width, height, lines)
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

func (m Model) processPositionTitle() string {
	total := len(m.candidates)
	if total == 0 {
		return "0 of 0"
	}
	return fmt.Sprintf("%d of %d", m.selected+1, total)
}

func (m Model) renderWhitelistView(width int) string {
	contentHeight := max(1, m.height-2)
	helpHeight := 1
	usableHeight := max(1, contentHeight-helpHeight)

	gap := 1
	boxWidth := width/2 - gap
	boxHeight := max(7, usableHeight/2)

	contentWidth := boxWidth - 4
	lines := []string{headerStyle.Render(whitelistHeader(contentWidth))}

	if len(m.whitelistEntries) == 0 {
		lines = append(lines, infoStyle.Render("No entries in whitelist"))
	} else {
		for i, name := range m.whitelistEntries {
			score, active := m.whitelistRisk(name)
			lines = append(lines, whitelistRow(name, score, active, i == m.whitelistSelected, contentWidth))
		}
	}

	box := renderBoxWithRightTitle("Whitelist", m.whitelistPositionTitle(), boxWidth, boxHeight, lines)

	boxLines := strings.Count(box, "\n") + 1
	filler := strings.Repeat("\n", max(0, usableHeight-boxLines))

	help := helpStyle.Render(WhitelistText)
	return box + filler + "\n" + m.statusLine(width) + "\n" + help
}

func (m Model) whitelistPositionTitle() string {
	total := len(m.whitelistEntries)
	if total == 0 {
		return "0 of 0"
	}
	return fmt.Sprintf("%d of %d", m.whitelistSelected+1, total)
}

func (m Model) whitelistRisk(name string) (int, bool) {
	for _, c := range m.allCandidates {
		if candidateName(c) == name {
			return c.Score, true
		}
	}
	return 0, false
}

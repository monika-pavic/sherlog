package tui

// Setzt die vollständigen TUI-Ansichten aus einzelnen Panels zusammen.

import (
	"strings"
)

const (
	mainHelpText      = "Up/Down Select  Enter/Right Access  d Details  l Add  w Whitelist  q Quit"
	whitelistHelpText = "Up/Down Select  r Remove from Whitelist  w Close  q Quit"
)

func (m Model) renderMainView(width int) string {
	if len(m.visibleCandidates) == 0 {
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
	right := m.renderCriticalWarningPanel(rightWidth, usableHeight)
	body := joinColumns(left, right, gap)
	status := m.statusLine(width)
	help := helpStyle.Render(mainHelpText)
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
		helpStyle.Render(mainHelpText),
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
		helpStyle.Render(mainHelpText),
	}, "\n")
}

func (m Model) renderEmptyMainView(width int) string {
	lines := []string{
		truncate(titleStyle.Render("Suspicious Processes"), width),
		truncate(infoStyle.Render("No candidates yet"), width),
		truncate(infoStyle.Render("Waiting for sherlog-core data over the unix socket"), width),
		m.statusLine(width),
		helpStyle.Render(mainHelpText),
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderNarrowMainView(width int, usableHeight int) string {
	processHeight := max(5, usableHeight/3)
	detailHeight := max(5, usableHeight/3)
	warningHeight := max(5, usableHeight-processHeight-detailHeight)
	parts := []string{
		m.renderProcessList(width, processHeight),
		m.renderProcessDetails(width, detailHeight),
		m.renderCriticalWarningPanel(width, warningHeight),
		m.statusLine(width),
		helpStyle.Render(mainHelpText),
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderCriticalWarningView(width int) string {
	contentWidth := width - 4
	contentHeight := max(0, m.height-8)
	lines := overflowLines(m.criticalWarningLines(contentWidth), m.detailScroll, contentHeight, contentWidth)

	panel := m.renderCriticalWarningBox(width, m.height-2, lines)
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
	help := helpStyle.Render(whitelistHelpText)
	return box + "\n" + m.statusLine(width) + "\n" + help
}

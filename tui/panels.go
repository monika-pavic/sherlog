package tui

// Baut die einzelnen Boxen, Tabellen und Statusbereiche der TUI.

import (
	"fmt"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

const maxPathsPerItem = 3

const minProcessNameWidth = 12

const (
	scoreBarSize = 12
	pidWidth     = 7
	typeWidth    = 9
	riskWidth    = scoreBarSize + 7
)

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
		lines = append(lines, padANSI("  ...", contentWidth))
	}
	for index := start; index < end; index++ {
		lines = append(lines, processRow(candidates[index], index == selected, contentWidth))
	}
	if bottomDots {
		lines = append(lines, padANSI("  ...", contentWidth))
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

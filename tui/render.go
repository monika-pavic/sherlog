package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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

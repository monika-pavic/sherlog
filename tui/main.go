package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

const (
	targetWidth  = 128
	targetHeight = 38
	minWidth     = 80
	minHeight    = 18
	processRows  = 5
	scoreBarSize = 12
)

type viewMode int

const (
	listView viewMode = iota
	detailView
)

type Model struct {
	processes    []api.ProcessInfo
	selected     int
	scroll       int
	detailScroll int
	width        int
	height       int
	mode         viewMode
}

type scoreItem struct {
	label string
	info  string
	paths []string
	score int
}

var (
	borderStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("45"))
	titleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true)
	headerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("25")).Bold(true)
	warnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	okStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	//mutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

func NewModel() Model {
	return Model{
		processes: api.DummyProcesses(),
		width:     targetWidth,
		height:    targetHeight,
	}
}

func Run() error {
	program := tea.NewProgram(
		NewModel(),
		tea.WithAltScreen(),
	)
	_, err := program.Run()
	return err
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = clamp(msg.Width, minWidth, targetWidth)
		m.height = clamp(msg.Height, minHeight, targetHeight)
		m.keepSelectedVisible()
		m.keepDetailScrollValid()
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "esc":
			m.mode = listView
			m.detailScroll = 0
		case "up":
			if m.mode == detailView {
				m.scrollDetail(-1)
			} else if m.selected > 0 {
				m.selected--
				m.detailScroll = 0
				m.keepSelectedVisible()
			}
		case "down":
			if m.mode == detailView {
				m.scrollDetail(1)
			} else if m.selected < len(m.processes)-1 {
				m.selected++
				m.detailScroll = 0
				m.keepSelectedVisible()
			}
		case "enter", "right":
			if m.mode == listView && len(m.processes) > 0 {
				m.mode = detailView
				m.detailScroll = 0
			}
		case "left", "delete", "backspace":
			if m.mode == detailView {
				m.mode = listView
				m.detailScroll = 0
			}
		}
	}

	return m, nil
}

func (m Model) View() string {
	width := clamp(m.width, minWidth, targetWidth)
	if m.mode == detailView {
		return m.renderDetailView(width)
	}
	return m.renderDashboard(width)
}

func (m Model) renderDashboard(width int) string {
	if width < 104 {
		return m.renderNarrowDashboard(width)
	}

	gap := 1
	leftWidth := width/2 - gap
	rightWidth := width - leftWidth - gap
	contentHeight := max(minHeight, m.height-2)
	processHeight := max(9, contentHeight/2)
	detailHeight := contentHeight - processHeight

	left := stackBlocks(
		m.renderProcessList(leftWidth, processHeight),
		m.renderProcessDetails(leftWidth, detailHeight),
	)
	right := m.renderAccessPanel(rightWidth, contentHeight)
	body := joinColumns(left, right, gap)
	help := helpStyle.Render("Up/Down Auswahl  Enter/Right Zugriffe  Esc Home  q Ende")
	return body + "\n" + help
}

func (m Model) renderNarrowDashboard(width int) string {
	processHeight := 8
	detailHeight := 7
	parts := []string{
		m.renderProcessList(width, processHeight),
		m.renderProcessDetails(width, detailHeight),
		helpStyle.Render("Up/Down Auswahl  Enter/Right Zugriffe  Esc Home  q Ende"),
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderDetailView(width int) string {
	contentWidth := width - 4
	contentHeight := max(0, m.height-6)
	lines := overflowLines(m.detailLines(contentWidth), m.detailScroll, contentHeight, contentWidth)

	return strings.Join([]string{
		m.renderDetailBox(width, m.height-2, lines),
		helpStyle.Render("Up/Down Scroll  Delete/Left Zurück  Esc Home  q Ende"),
	}, "\n")
}

func (m Model) renderDetailBox(width int, height int, lines []string) string {
	contentWidth := width - 4
	header := detailHeaderLine(m.selectedProcess(), contentWidth)
	separator := borderStyle.Render(strings.Repeat("-", max(0, contentWidth)))
	contentHeight := max(0, height-4)
	lines = overflowLines(lines, 0, contentHeight, contentWidth)

	rendered := make([]string, 0, height)
	rendered = append(rendered, borderStyle.Render(boxTop(m.processCountTitle(), width)))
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
	lines := []string{
		headerStyle.Render(processHeader(width - 4)),
	}

	for row := 0; row < m.visibleProcessRows(); row++ {
		index, ok := m.processIndexAtRow(row)
		line := m.processIndicatorAtRow(row, width-4)
		if ok {
			line = processRow(m.processes[index], index == m.selected, width-4)
		}
		lines = append(lines, line)
	}

	return renderBox("Auffaellige Prozesse", width, height, lines)
}

func (m Model) renderProcessDetails(width int, height int) string {
	process := m.selectedProcess()
	events := process.EventFiles
	if len(events) == 0 {
		events = []string{"keine"}
	}

	contentWidth := width - 4
	lines := []string{
		detailTwoColumnLine(
			fmt.Sprintf("PID:     %d", process.PID),
			fmt.Sprintf("Status:  %s", fallback(process.State, "unknown")),
			contentWidth,
		),
		fmt.Sprintf("Name:    %s", process.Name),
		fmt.Sprintf("Binary:  %s", binaryPath(process.Cmdline)),
		truncate(fmt.Sprintf("Command: %s", fallback(process.Cmdline, "keine Daten")), contentWidth),
		"",
		"Input-Events:",
	}
	for _, eventFile := range events {
		lines = append(lines, truncate("  "+eventFile, contentWidth))
	}

	return renderBox("Details", width, height, lines)
}

func (m Model) renderAccessPanel(width int, height int) string {
	process := m.selectedProcess()
	lines := []string{
		titleStyle.Render(m.processCountTitle()),
	}
	for _, item := range scoreItems(process) {
		lines = append(lines, accessHeaderLine(item, width-4))
		lines = append(lines, truncate("  "+item.info, width-4))
		for _, path := range item.paths {
			lines = append(lines, truncate("  "+path, width-4))
		}
		lines = append(lines, "")
	}

	return renderBox("", width, height, lines)
}

func (m Model) processCountTitle() string {
	total := len(m.processes)
	if total == 0 {
		return "Prozess 0 von 0"
	}
	return fmt.Sprintf("Prozess %d von %d", m.selected+1, total)
}

func (m Model) detailLines(width int) []string {
	process := m.selectedProcess()
	lines := []string{}
	for _, item := range scoreItems(process) {
		lines = append(lines, accessHeaderLine(item, width))
		lines = append(lines, truncate("  "+item.info, width))
		for _, path := range item.paths {
			lines = append(lines, truncate("  "+path, width))
		}
		lines = append(lines, "")
	}
	return lines
}

func (m *Model) keepSelectedVisible() {
	if m.selected < m.scroll {
		m.scroll = m.selected
	}
	for m.selected >= m.scroll+m.visibleDataRows() {
		m.scroll++
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
	maxScroll := max(0, len(m.processes)-1)
	if m.scroll > maxScroll {
		m.scroll = maxScroll
	}
}

func (m *Model) scrollDetail(delta int) {
	m.detailScroll += delta
	m.keepDetailScrollValid()
}

func (m *Model) keepDetailScrollValid() {
	contentWidth := clamp(m.width, minWidth, targetWidth) - 4
	contentHeight := max(0, m.height-6)
	maxScroll := maxDetailScroll(len(m.detailLines(contentWidth)), contentHeight)
	m.detailScroll = clamp(m.detailScroll, 0, maxScroll)
}

func (m Model) visibleProcessRows() int {
	return processRows
}

func (m Model) visibleDataRows() int {
	rows := processRows
	if m.scroll > 0 {
		rows--
	}
	if m.hasProcessesBelow(rows) {
		rows--
	}
	return max(1, rows)
}

func (m Model) processIndexAtRow(row int) (int, bool) {
	if row < 0 || row >= processRows {
		return 0, false
	}

	dataStart := 0
	if m.scroll > 0 {
		if row == 0 {
			return 0, false
		}
		dataStart = 1
	}

	dataRows := processRows - dataStart
	if m.hasProcessesBelow(dataRows) {
		dataRows--
		if row == processRows-1 {
			return 0, false
		}
	}

	dataOffset := row - dataStart
	if dataOffset < 0 || dataOffset >= dataRows {
		return 0, false
	}

	index := m.scroll + dataOffset
	if index < 0 || index >= len(m.processes) {
		return 0, false
	}
	return index, true
}

func (m Model) hasProcessesBelow(rows int) bool {
	return m.scroll+rows < len(m.processes)
}

func (m Model) processIndicatorAtRow(row int, width int) string {
	if row == 0 && m.scroll > 0 {
		return padRight("  ...", width)
	}
	dataStart := 0
	if m.scroll > 0 {
		dataStart = 1
	}
	if row == processRows-1 && m.hasProcessesBelow(processRows-dataStart) {
		return padRight("  ...", width)
	}
	return ""
}

func (m Model) selectedProcess() api.ProcessInfo {
	if len(m.processes) == 0 {
		return api.ProcessInfo{}
	}
	if m.selected < 0 || m.selected >= len(m.processes) {
		return m.processes[0]
	}
	return m.processes[m.selected]
}

func processRow(process api.ProcessInfo, selected bool, width int) string {
	nameWidth := max(12, width-scoreBarSize-25)
	prefix := "  "
	if selected {
		prefix = "> "
	}
	left := fmt.Sprintf("%s%-7d %-*s ", prefix, process.PID, nameWidth, truncate(process.Name, nameWidth))
	score := fmt.Sprintf("%3d%%", process.RiskScore)
	if selected {
		row := selectedStyle.Render(left) +
			riskStyle(process.RiskScore, true).Render(score) +
			selectedStyle.Render(" ") +
			processRiskBar(process.RiskScore, scoreBarSize, true)
		return row + selectedStyle.Render(strings.Repeat(" ", max(0, width-lipgloss.Width(row))))
	}
	row := left + riskStyle(process.RiskScore, false).Render(score) + " " + processRiskBar(process.RiskScore, scoreBarSize, false)
	row = padANSI(row, width)
	return row
}

func processHeader(width int) string {
	nameWidth := max(12, width-scoreBarSize-25)
	return truncate(fmt.Sprintf("  %-7s %-*s %s", "PID", nameWidth, "Name", "Risiko"), width)
}

func detailHeaderLine(process api.ProcessInfo, width int) string {
	nameWidth := max(12, width-scoreBarSize-25)
	left := fmt.Sprintf("  %-7d %-*s ", process.PID, nameWidth, truncate(process.Name, nameWidth))
	score := fmt.Sprintf("%3d%%", process.RiskScore)
	line := headerStyle.Render(left) +
		riskStyle(process.RiskScore, false).Bold(true).Render(score) +
		headerStyle.Render(" ") +
		processRiskBar(process.RiskScore, scoreBarSize, false)
	return padANSI(line, width)
}

func detailTwoColumnLine(left string, right string, width int) string {
	if width <= 0 {
		return ""
	}
	gap := 2
	if len([]rune(left))+gap+len([]rune(right)) > width {
		columnWidth := max(1, (width-gap)/2)
		left = truncate(left, columnWidth)
		right = truncate(right, max(1, width-columnWidth-gap))
	}
	spaces := max(1, width-len([]rune(left))-len([]rune(right)))
	return truncate(left+strings.Repeat(" ", spaces)+right, width)
}

func accessHeaderLine(item scoreItem, width int) string {
	icon := okStyle.Render("+")
	labelStyle := okStyle
	if item.score > 0 {
		icon = warnStyle.Render("!")
		labelStyle = warnStyle
	}
	labelWidth := max(10, width-scoreBarSize-12)
	label := labelStyle.Render(truncate(item.label, labelWidth))
	bar := riskBar(item.score, scoreBarSize)
	score := fmt.Sprintf("%2d/10", item.score)
	return padANSI(fmt.Sprintf("%s %-*s %s %s", icon, labelWidth, label, bar, score), width)
}

func scoreItems(process api.ProcessInfo) []scoreItem { //Hier werden die Bewertungskriterien für die Prozesse definiert (dummy data)
	keyboardScore := 0
	if len(process.EventFiles) > 0 {
		keyboardScore = min(10, 4+len(process.EventFiles)*2)
	}
	networkScore := 0
	if process.RiskScore >= 60 {
		networkScore = 8
	}
	readScore := min(10, len(process.EventFiles)*2)
	writeScore := 0
	if process.RiskScore >= 70 {
		writeScore = 7
	}
	displayScore := 0
	if strings.Contains(process.Name, "screen") || strings.Contains(process.Cmdline, "clipboard") {
		displayScore = 8
	}

	return []scoreItem{ //Hardcodierte Bewertungskriterien basierend auf den Prozessinformationen	(dummy data)
		{
			label: "Tastatureingaben",
			info:  "WARN: /dev/input/event Handles",
			paths: pathsOrNone(process.EventFiles, "/dev/input/event*"),
			score: keyboardScore,
		},
		{
			label: "Netzwerk",
			info:  "WARN: offene Socket-Handles",
			paths: []string{"socket:[27496]", "socket:[28346]", "socket:[28658]"},
			score: networkScore,
		},
		{
			label: "Dateien lesen",
			info:  "INFO: geoeffnete Dateipfade",
			paths: []string{"/dev/null", "/home/ronaldo/.local/share/session"},
			score: readScore,
		},
		{
			label: "Dateien schreiben",
			info:  "WARN: FDs mit Schreibrechten",
			paths: []string{"/dev/dri/card0", "/tmp/sherlog-cache"},
			score: writeScore,
		},
		{
			label: "Display/Clipboard",
			info:  "WARN: X11/Wayland Handles",
			paths: []string{"/run/user/1000/wayland-0.lock"},
			score: displayScore,
		},
	}
}

func riskBar(score int, width int) string {
	score = clamp(score, 0, 10)
	filled := score * width / 10
	bar := strings.Repeat(" ", filled) + strings.Repeat(".", width-filled)
	style := okStyle
	if score >= 7 {
		style = warnStyle
	} else if score >= 4 {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	}
	return style.Render(bar)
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
	contentWidth := width - 4
	contentHeight := max(0, height-2)
	lines = overflowLines(lines, 0, contentHeight, contentWidth)
	rendered := make([]string, 0, height)
	rendered = append(rendered, borderStyle.Render(boxTop(title, width)))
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
	return borderStyle.Render("| ") + padANSI(line, width) + borderStyle.Render(" |")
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
		return "keine Daten"
	}
	return fields[0]
}

func pathsOrNone(paths []string, fallback string) []string {
	if len(paths) == 0 {
		return []string{"kein Zugriff erkannt: " + fallback}
	}
	return paths
}

func padRight(value string, width int) string {
	value = truncate(value, width)
	return value + strings.Repeat(" ", max(0, width-len([]rune(value))))
}

func padANSI(value string, width int) string {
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
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width == 1 {
		return "."
	}
	return string(runes[:width-1]) + "."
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

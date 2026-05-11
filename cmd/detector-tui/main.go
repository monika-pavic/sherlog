package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/core"
)

const scanInterval = 5 * time.Second

var (
	appStyle = lipgloss.NewStyle().
			Padding(0, 1)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Bold(true)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("88")).
			Bold(true)

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("246"))

	okStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("42")).
		Bold(true)

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	riskLowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))

	riskMidStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214"))

	riskHighStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	riskEmptyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("238"))

	hintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))
)

type model struct {
	width        int
	height       int
	selected     int
	accessScroll int
	processes    []processView
	err          error
	lastScan     time.Time
	scanning     bool
}

type processView = core.SuspiciousProcess
type fdView = core.FileDescriptor

type scanResultMsg struct {
	processes []processView
	err       error
	scannedAt time.Time
}

type tickMsg time.Time

func main() {
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "detector tui failed: %v\n", err)
		os.Exit(1)
	}
}

func newModel() model {
	return model{
		selected: -1,
		scanning: true,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(scanCmd(), tickCmd())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "up", "k":
			if len(m.processes) > 0 && m.selected > 0 {
				m.selected--
				m.accessScroll = 0
			}
		case "down", "j":
			if len(m.processes) > 0 && m.selected < len(m.processes)-1 {
				m.selected++
				m.accessScroll = 0
			}
		case "pgup", "ctrl+u", "left":
			m.accessScroll = max(0, m.accessScroll-5)
		case "pgdown", "ctrl+d", "right":
			m.accessScroll += 5
		case "home":
			m.accessScroll = 0
		case "end":
			m.accessScroll = 999999
		case "r":
			m.scanning = true
			return m, scanCmd()
		}
	case tickMsg:
		m.scanning = true
		return m, tea.Batch(scanCmd(), tickCmd())
	case scanResultMsg:
		m.processes = msg.processes
		m.err = msg.err
		m.lastScan = msg.scannedAt
		m.scanning = false
		if len(m.processes) == 0 {
			m.selected = -1
		} else if m.selected < 0 {
			m.selected = 0
		} else if m.selected >= len(m.processes) {
			m.selected = len(m.processes) - 1
		}
	}

	return m, nil
}

func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Starting Sherlog Detector TUI..."
	}

	bodyHeight := max(8, m.height-3)
	leftWidth := max(34, min(54, m.width/2-2))
	rightWidth := max(36, m.width-leftWidth-5)
	topHeight := max(8, bodyHeight/2)
	bottomHeight := max(8, bodyHeight-topHeight)

	left := lipgloss.JoinVertical(
		lipgloss.Left,
		m.renderProcessList(leftWidth, topHeight),
		m.renderProcessDetails(leftWidth, bottomHeight),
	)
	right := m.renderAccessPanel(rightWidth, bodyHeight)

	content := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	return appStyle.Render(content + "\n" + m.renderFooter())
}

func (m model) renderProcessList(width, height int) string {
	lines := []string{titleStyle.Render("Auffaellige Prozesse")}

	if len(m.processes) == 0 {
		msg := "Keine auffaelligen Prozesse gefunden."
		if m.err != nil {
			msg = "Scan-Fehler: " + m.err.Error()
		}
		lines = append(lines, "", mutedStyle.Render(wrapLine(msg, width-4)))
		return panel(width, height, strings.Join(lines, "\n"))
	}

	visible := max(1, height-4)
	start := 0
	if m.selected >= visible {
		start = m.selected - visible + 1
	}
	end := min(len(m.processes), start+visible)

	for i := start; i < end; i++ {
		p := m.processes[i]
		row := fmt.Sprintf("PID %-7d %-18s Risiko %02d", p.PID, emptyFallback(p.Name, "unknown"), p.RiskScore)
		row = truncate(row, width-4)
		if i == m.selected {
			lines = append(lines, selectedStyle.Width(width-4).Render(row))
			continue
		}
		lines = append(lines, row)
	}

	return panel(width, height, strings.Join(lines, "\n"))
}

func (m model) renderProcessDetails(width, height int) string {
	lines := []string{titleStyle.Render("Details")}
	p, ok := m.selectedProcess()
	if !ok {
		lines = append(lines, "", mutedStyle.Render("Kein Prozess ausgewaehlt."))
		return panel(width, height, strings.Join(lines, "\n"))
	}

	lines = append(lines,
		field("PID", strconv.Itoa(p.PID), width),
		field("Name", emptyFallback(p.Name, "unknown"), width),
		field("Status", emptyFallback(p.State, "unknown"), width),
		field("PPID", strconv.Itoa(p.PPID), width),
		field("UID", emptyFallback(p.UID, "unknown"), width),
		field("Binary", emptyFallback(p.Exe, "unknown"), width),
		field("CWD", emptyFallback(p.Cwd, "unknown"), width),
		field("Command", emptyFallback(p.Cmdline, "unknown"), width),
		"",
		mutedStyle.Render("Input-Events:"),
	)

	if len(p.EventFiles) == 0 {
		lines = append(lines, "  none")
	} else {
		for _, file := range p.EventFiles {
			lines = append(lines, "  "+truncate(file, width-6))
		}
	}

	return panel(width, height, strings.Join(lines, "\n"))
}

func (m model) renderAccessPanel(width, height int) string {
	contentHeight := max(1, height-3)
	p, ok := m.selectedProcess()
	if !ok {
		lines := []string{titleStyle.Render("Datenzugriffe")}
		lines = append(lines, "", mutedStyle.Render("Waehle links einen Prozess aus."))
		return panel(width, height, strings.Join(lines, "\n"))
	}

	var lines []string
	for _, access := range p.Accesses {
		icon := okStyle.Render("✓")
		status := "kein Zugriff erkannt"
		lineStyle := lipgloss.NewStyle()
		points := 0
		if access.Active {
			icon = warnStyle.Render("⚠")
			status = access.Severity
			lineStyle = warnStyle
			points = access.RiskPoints
		}

		lines = append(lines, accessRiskLine(width-4, icon, lineStyle.Render(access.Name), points))
		lines = append(lines, "  "+mutedStyle.Render(truncate(status+": "+access.Description, width-6)))
		for _, example := range firstN(access.Examples, 3) {
			lines = append(lines, "  "+truncate(example, width-6))
		}
		lines = append(lines, "")
	}

	if len(p.FDs) > 0 {
		lines = append(lines, mutedStyle.Render("Offene Handles:"))
		for _, fd := range firstNFD(p.FDs, 8) {
			lines = append(lines, "  "+truncate(fd.Mode+" "+fd.Target, width-6))
		}
	}

	visibleHeight := max(1, contentHeight-1)
	maxScroll := max(0, len(lines)-visibleHeight)
	scroll := min(m.accessScroll, maxScroll)
	title := "Datenzugriffe"
	if maxScroll > 0 {
		title = fmt.Sprintf("Datenzugriffe  %d/%d", scroll+1, maxScroll+1)
	}

	visible := scrollLines(lines, scroll, visibleHeight)
	content := strings.Join(append([]string{titleStyle.Render(title)}, visible...), "\n")
	return panelNoCrop(width, height, content)
}

func (m model) renderFooter() string {
	parts := []string{"↑/↓ Auswahl", "←/→ Zugriff scroll", "r Scan", "q Ende"}
	if !m.lastScan.IsZero() {
		parts = append(parts, "letzter Scan "+m.lastScan.Format("15:04:05"))
	}
	if m.scanning {
		parts = append(parts, "scannt...")
	}
	return hintStyle.Render(strings.Join(parts, "  |  "))
}

func (m model) selectedProcess() (processView, bool) {
	if m.selected < 0 || m.selected >= len(m.processes) {
		return processView{}, false
	}
	return m.processes[m.selected], true
}

func tickCmd() tea.Cmd {
	return tea.Tick(scanInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func scanCmd() tea.Cmd {
	return func() tea.Msg {
		processes, err := scanSuspiciousProcesses()
		return scanResultMsg{
			processes: processes,
			err:       err,
			scannedAt: time.Now(),
		}
	}
}

func scanSuspiciousProcesses() ([]processView, error) {
	return core.DetectSuspiciousProcesses("/dev/input")
}

func panel(width, height int, content string) string {
	return panelStyle.Width(width - 2).Height(height - 2).Render(cropLines(content, max(1, height-3)))
}

func panelNoCrop(width, height int, content string) string {
	return panelStyle.Width(width - 2).Height(height - 2).Render(content)
}

func field(name, value string, width int) string {
	return mutedStyle.Render(name+": ") + truncate(value, max(8, width-len(name)-6))
}

func wrapLine(value string, width int) string {
	words := strings.Fields(value)
	if len(words) == 0 {
		return ""
	}

	var lines []string
	current := words[0]
	for _, word := range words[1:] {
		if len(current)+1+len(word) > width {
			lines = append(lines, current)
			current = word
			continue
		}
		current += " " + word
	}
	lines = append(lines, current)
	return strings.Join(lines, "\n")
}

func cropLines(value string, maxLines int) string {
	lines := strings.Split(value, "\n")
	if len(lines) <= maxLines {
		return value
	}
	if maxLines <= 1 {
		return "…"
	}
	return strings.Join(append(lines[:maxLines-1], "…"), "\n")
}

func scrollLines(lines []string, offset, height int) []string {
	if len(lines) == 0 || height <= 0 {
		return nil
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(lines) {
		offset = max(0, len(lines)-1)
	}
	end := min(len(lines), offset+height)
	return lines[offset:end]
}

func riskBar(points, maxPoints int) string {
	points = max(0, min(points, maxPoints))
	filled := strings.Repeat("█", points)
	empty := strings.Repeat("░", maxPoints-points)

	style := riskLowStyle
	if points >= 7 {
		style = riskHighStyle
	} else if points >= 4 {
		style = riskMidStyle
	}

	return style.Render(filled) + riskEmptyStyle.Render(empty)
}

func accessRiskLine(width int, icon, name string, points int) string {
	left := fmt.Sprintf("%s %s", icon, name)
	right := fmt.Sprintf("%s %2d/10", riskBar(points, 10), points)
	spacerWidth := max(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	return left + strings.Repeat(" ", spacerWidth) + right
}

func truncate(value string, width int) string {
	if width <= 0 || len(value) <= width {
		return value
	}
	if width <= 1 {
		return value[:width]
	}
	return value[:width-1] + "…"
}

func emptyFallback(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func firstN(values []string, n int) []string {
	if len(values) <= n {
		return values
	}
	return values[:n]
}

func firstNFD(values []fdView, n int) []fdView {
	if len(values) <= n {
		return values
	}
	return values[:n]
}

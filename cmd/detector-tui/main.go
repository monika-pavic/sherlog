package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/types"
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

	hintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))
)

type model struct {
	width     int
	height    int
	selected  int
	processes []processView
	err       error
	lastScan  time.Time
	scanning  bool
}

type processView struct {
	PID        int
	Name       string
	State      string
	PPID       int
	UID        string
	Cmdline    string
	Exe        string
	Cwd        string
	EventFiles []string
	FDs        []fdView
	Accesses   []accessView
	RiskScore  int
}

type fdView struct {
	Target string
	Mode   string
}

type accessView struct {
	Name        string
	Description string
	Active      bool
	Severity    string
	Examples    []string
}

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
			}
		case "down", "j":
			if len(m.processes) > 0 && m.selected < len(m.processes)-1 {
				m.selected++
			}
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
	lines := []string{titleStyle.Render("Datenzugriffe")}
	p, ok := m.selectedProcess()
	if !ok {
		lines = append(lines, "", mutedStyle.Render("Waehle links einen Prozess aus."))
		return panel(width, height, strings.Join(lines, "\n"))
	}

	for _, access := range p.Accesses {
		icon := okStyle.Render("✓")
		status := "kein Zugriff erkannt"
		lineStyle := lipgloss.NewStyle()
		if access.Active {
			icon = warnStyle.Render("⚠")
			status = access.Severity
			lineStyle = warnStyle
		}

		lines = append(lines, fmt.Sprintf("%s %s", icon, lineStyle.Render(access.Name)))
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

	return panel(width, height, strings.Join(lines, "\n"))
}

func (m model) renderFooter() string {
	parts := []string{"↑/↓ Auswahl", "r Scan", "q Ende"}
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
	scanner, err := input_events.NewInputEventScanner("/dev/input")
	if err != nil {
		return nil, err
	}

	results, err := scanner.Scan()
	if err != nil {
		return nil, err
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].PID < results[j].PID
	})

	processes := make([]processView, 0, len(results))
	for _, result := range results {
		processes = append(processes, buildProcessView(result))
	}

	sort.Slice(processes, func(i, j int) bool {
		if processes[i].RiskScore == processes[j].RiskScore {
			return processes[i].PID < processes[j].PID
		}
		return processes[i].RiskScore > processes[j].RiskScore
	})

	return processes, nil
}

func buildProcessView(result types.EventFilesResult) processView {
	pid := result.PID
	status := readStatus(pid)
	fds := readFDs(pid)
	cmdline := readCmdline(pid)
	if cmdline == "" {
		cmdline = status["Name"]
	}

	p := processView{
		PID:        pid,
		Name:       status["Name"],
		State:      status["State"],
		PPID:       atoiDefault(status["PPid"], 0),
		UID:        firstField(status["Uid"]),
		Cmdline:    cmdline,
		Exe:        readlinkFallback(fmt.Sprintf("/proc/%d/exe", pid)),
		Cwd:        readlinkFallback(fmt.Sprintf("/proc/%d/cwd", pid)),
		EventFiles: result.EventFiles,
		FDs:        fds,
	}
	p.Accesses = buildAccessList(p)
	p.RiskScore = riskScore(p.Accesses)
	return p
}

func buildAccessList(p processView) []accessView {
	var (
		readFiles       []string
		writeFiles      []string
		networkSockets  []string
		displayHandles  []string
		audioHandles    []string
		cameraHandles   []string
		ttyHandles      []string
		sensitiveFiles  []string
		memoryMapStatus []string
	)

	for _, fd := range p.FDs {
		target := fd.Target
		switch {
		case strings.HasPrefix(target, "socket:"):
			networkSockets = append(networkSockets, target)
		case strings.Contains(target, "/tmp/.X11-unix") || strings.Contains(target, "wayland-"):
			displayHandles = append(displayHandles, target)
		case strings.HasPrefix(target, "/dev/snd") || strings.HasPrefix(target, "/dev/audio"):
			audioHandles = append(audioHandles, target)
		case strings.HasPrefix(target, "/dev/video"):
			cameraHandles = append(cameraHandles, target)
		case strings.HasPrefix(target, "/dev/tty") || strings.HasPrefix(target, "/dev/pts"):
			ttyHandles = append(ttyHandles, target)
		case isSensitivePath(target):
			sensitiveFiles = append(sensitiveFiles, target)
		}

		if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "/dev/input/event") {
			readFiles = append(readFiles, target)
			if fd.Mode == "write" || fd.Mode == "read/write" {
				writeFiles = append(writeFiles, target)
			}
		}
	}

	if fileReadable(fmt.Sprintf("/proc/%d/maps", p.PID)) {
		memoryMapStatus = append(memoryMapStatus, fmt.Sprintf("/proc/%d/maps", p.PID))
	}

	return []accessView{
		{
			Name:        "Tastatureingaben",
			Description: "/dev/input/event Handles",
			Active:      len(p.EventFiles) > 0,
			Severity:    "WARN",
			Examples:    p.EventFiles,
		},
		{
			Name:        "Netzwerk",
			Description: "offene Socket-Handles",
			Active:      len(networkSockets) > 0,
			Severity:    "WARN",
			Examples:    networkSockets,
		},
		{
			Name:        "Dateien lesen",
			Description: "geoeffnete Dateipfade",
			Active:      len(readFiles) > 0,
			Severity:    "INFO",
			Examples:    compactStrings(readFiles),
		},
		{
			Name:        "Dateien schreiben",
			Description: "FDs mit Schreibrechten",
			Active:      len(writeFiles) > 0,
			Severity:    "WARN",
			Examples:    compactStrings(writeFiles),
		},
		{
			Name:        "Display/Clipboard",
			Description: "X11/Wayland Handles",
			Active:      len(displayHandles) > 0,
			Severity:    "WARN",
			Examples:    displayHandles,
		},
		{
			Name:        "Audio",
			Description: "/dev/snd oder /dev/audio",
			Active:      len(audioHandles) > 0,
			Severity:    "WARN",
			Examples:    audioHandles,
		},
		{
			Name:        "Kamera",
			Description: "/dev/video Handles",
			Active:      len(cameraHandles) > 0,
			Severity:    "WARN",
			Examples:    cameraHandles,
		},
		{
			Name:        "Terminal",
			Description: "TTY/PTY Handles",
			Active:      len(ttyHandles) > 0,
			Severity:    "INFO",
			Examples:    ttyHandles,
		},
		{
			Name:        "Sensible Dateien",
			Description: "SSH, Browser- oder Secret-Pfade",
			Active:      len(sensitiveFiles) > 0,
			Severity:    "WARN",
			Examples:    compactStrings(sensitiveFiles),
		},
		{
			Name:        "Memory Maps",
			Description: "Prozess-Mappings lesbar",
			Active:      len(memoryMapStatus) > 0,
			Severity:    "INFO",
			Examples:    memoryMapStatus,
		},
	}
}

func readStatus(pid int) map[string]string {
	file, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return map[string]string{}
	}
	defer file.Close()

	result := map[string]string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), ":")
		if !ok {
			continue
		}
		result[key] = strings.TrimSpace(value)
	}
	return result
}

func readCmdline(pid int) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return ""
	}
	cmd := strings.ReplaceAll(string(data), "\x00", " ")
	return strings.TrimSpace(cmd)
}

func readFDs(pid int) []fdView {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}

	fds := make([]fdView, 0, len(entries))
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join(fdDir, entry.Name()))
		if err != nil {
			continue
		}
		fds = append(fds, fdView{
			Target: strings.TrimSuffix(target, " (deleted)"),
			Mode:   fdMode(pid, entry.Name()),
		})
	}

	sort.Slice(fds, func(i, j int) bool {
		return fds[i].Target < fds[j].Target
	})
	return fds
}

func fdMode(pid int, fd string) string {
	flags, err := readFDFlags(fmt.Sprintf("/proc/%d/fdinfo/%s", pid, fd))
	if err != nil {
		return "read"
	}

	const (
		oAccmode = 3
		oWronly  = 1
		oRdwr    = 2
	)

	switch flags & oAccmode {
	case oWronly:
		return "write"
	case oRdwr:
		return "read/write"
	default:
		return "read"
	}
}

func readFDFlags(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "flags:") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		value, err := strconv.ParseInt(parts[1], 8, 64)
		if err != nil {
			return 0, err
		}
		return int(value), nil
	}

	return 0, fmt.Errorf("flags not found")
}

func riskScore(accesses []accessView) int {
	score := 0
	for _, access := range accesses {
		if !access.Active {
			continue
		}
		switch access.Severity {
		case "WARN":
			score += 20
		default:
			score += 7
		}
	}
	return min(score, 99)
}

func isSensitivePath(path string) bool {
	p := strings.ToLower(path)
	sensitiveParts := []string{
		"/.ssh/",
		"/.gnupg/",
		"/keyring",
		"/secrets",
		"/password",
		"/cookies",
		"/login data",
		"/firefox/",
		"/chromium/",
		"/google-chrome/",
	}
	for _, part := range sensitiveParts {
		if strings.Contains(p, part) {
			return true
		}
	}
	return false
}

func fileReadable(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}

func readlinkFallback(path string) string {
	target, err := os.Readlink(path)
	if err != nil {
		return ""
	}
	return target
}

func panel(width, height int, content string) string {
	return panelStyle.Width(width - 2).Height(height - 2).Render(cropLines(content, max(1, height-3)))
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

func firstField(value string) string {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func atoiDefault(value string, fallback int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}

func compactStrings(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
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

package tui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/tui/store"
)

const (
	targetWidth  = 128
	targetHeight = 38
	minWidth     = 80
	minHeight    = 18
	processRows  = 5
	scoreBarSize = 12
	pidWidth     = 7
	typeWidth    = 9
	riskWidth    = scoreBarSize + 7
	refreshEvery = 2 * time.Second
)

type viewMode int

const (
	mainView viewMode = iota
	processDetailsView
	detailViewForWarnings
	whitelistView
)

type Model struct {
	candidates        []api.ProcessCandidate
	selected          int
	scroll            int
	detailScroll      int
	width             int
	height            int
	mode              viewMode
	socketPath        string
	connected         bool
	status            string
	lastUpdate        time.Time
	whitelistEntries  []string
	whitelistSelected int
	whitelistScroll   int
	allCandidates     []api.ProcessCandidate
}

type refreshMsg struct{}

type loadedMsg struct {
	response  api.ProcessesResponse
	err       error
	connected bool
	status    string
}

type detailItem struct {
	label string
	info  string
	paths []string
}

func NewModel() Model {
	return Model{
		candidates:       nil,
		width:            1,
		height:           1,
		socketPath:       api.DefaultSocketPath(),
		status:           "offline: waiting for live data",
		whitelistEntries: store.GlobalWhitelist.List(),
	}
}

func Run() error {
	store.Init()

	program := tea.NewProgram(
		NewModel(),
		tea.WithAltScreen(),
	)
	_, err := program.Run()
	return err
}

func (m Model) Init() tea.Cmd {
	return fetchProcessesCmd(m.socketPath)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case refreshMsg:
		return m, fetchProcessesCmd(m.socketPath)
	case loadedMsg:
		m.allCandidates = msg.response.Candidates
		filtered := make([]api.ProcessCandidate, 0)
		for _, c := range msg.response.Candidates {
			if !store.GlobalWhitelist.Contains(candidateName(c)) {
				filtered = append(filtered, c)
			}
		}
		m.candidates = filtered
		m.candidates = sortedCandidatesByRisk(filtered)
		m.lastUpdate = time.Now()
		if msg.err != nil {
			m.connected = false
			m.status = msg.status + ": " + msg.err.Error()
			return m, tea.Tick(refreshEvery, func(time.Time) tea.Msg { return refreshMsg{} })
		}
		m.connected = msg.connected
		m.status = msg.status
		m.keepSelectedVisible()
		m.keepWhitelistSelectedVisible()
		m.keepDetailScrollValid()
		return m, tea.Tick(refreshEvery, func(time.Time) tea.Msg { return refreshMsg{} })
	case tea.WindowSizeMsg:
		m.width = max(1, msg.Width)
		m.height = max(1, msg.Height)
		m.keepSelectedVisible()
		m.keepWhitelistSelectedVisible()
		m.keepDetailScrollValid()
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "l":
			if m.mode == mainView && len(m.candidates) > 0 {
				name := candidateName(m.selectedCandidate())
				store.GlobalWhitelist.Add(name)
				m.whitelistEntries = store.GlobalWhitelist.List()
				go sendWhitelistRequest(m.socketPath, name)
			}
		case "w":
			if m.mode == mainView {
				m.mode = whitelistView
				m.whitelistEntries = store.GlobalWhitelist.List()
				m.whitelistSelected = 0
				m.whitelistScroll = 0
			} else if m.mode == whitelistView {
				m.mode = mainView
			}
		case "d":
			if m.mode == mainView && len(m.candidates) > 0 {
				m.mode = processDetailsView
				m.detailScroll = 0
			} else if m.mode == processDetailsView {
				m.mode = mainView
				m.detailScroll = 0
			}
		case "r":
			whitelisted := m.whitelistedCandidates()
			if m.mode == whitelistView && len(whitelisted) > 0 {
				name := candidateName(whitelisted[m.whitelistSelected])
				store.GlobalWhitelist.Remove(name)
				m.whitelistEntries = store.GlobalWhitelist.List()
				m.keepWhitelistSelectedVisible()
			}
		case "esc":
			if m.mode == detailViewForWarnings || m.mode == processDetailsView {
				m.mode = mainView
				m.detailScroll = 0
			}
		case "up":
			if m.mode == detailViewForWarnings || m.mode == processDetailsView {
				m.scrollDetail(-1)
			} else if m.mode == whitelistView {
				if m.whitelistSelected > 0 {
					m.whitelistSelected--
					m.keepWhitelistSelectedVisible()
				}
			} else if m.selected > 0 {
				m.selected--
				m.detailScroll = 0
				m.keepSelectedVisible()
			}
		case "down":
			if m.mode == detailViewForWarnings || m.mode == processDetailsView {
				m.scrollDetail(1)
			} else if m.mode == whitelistView {
				if m.whitelistSelected < len(m.whitelistedCandidates())-1 {
					m.whitelistSelected++
					m.keepWhitelistSelectedVisible()
				}
			} else if m.selected < len(m.candidates)-1 {
				m.selected++
				m.detailScroll = 0
				m.keepSelectedVisible()
			}
		case "enter", "right":
			if m.mode == mainView && len(m.candidates) > 0 {
				m.mode = detailViewForWarnings
				m.detailScroll = 0
			}
		case "left", "delete", "backspace":
			if m.mode == detailViewForWarnings || m.mode == processDetailsView {
				m.mode = mainView
				m.detailScroll = 0
			}
		}
	}

	return m, nil
}

func (m Model) View() string {
	width := max(1, m.width)
	switch m.mode {
	case processDetailsView:
		return m.renderFullProcessDetailsView(width)
	case detailViewForWarnings:
		return m.renderDetailViewForWarnings(width)
	case whitelistView:
		return m.renderWhitelistView(width)
	default:
		return m.renderMainView(width)
	}
}

func fetchProcessesCmd(socketPath string) tea.Cmd {
	return func() tea.Msg {
		conn, err := dialAPISocket(socketPath)
		if err != nil {
			return loadedMsg{err: err, status: "offline: api socket unavailable"}
		}
		defer conn.Close()

		if _, err := fmt.Fprintln(conn, "GET /processes"); err != nil {
			return loadedMsg{err: err, status: "offline: request failed"}
		}

		payload, err := io.ReadAll(conn)
		if err != nil {
			return loadedMsg{err: err, status: "offline: response failed"}
		}

		var response struct {
			Candidates []api.ProcessCandidate `json:"candidates"`
			Error      string                 `json:"error"`
		}
		if err := json.Unmarshal(payload, &response); err != nil {
			return loadedMsg{err: err, status: "offline: invalid api response"}
		}
		if response.Error != "" {
			return loadedMsg{err: errors.New(response.Error), status: "offline: api reported error"}
		}

		return loadedMsg{
			response:  api.ProcessesResponse{Candidates: response.Candidates},
			connected: true,
			status:    fmt.Sprintf("live: %d candidate(s)", len(response.Candidates)),
		}
	}
}

func dialAPISocket(primaryPath string) (net.Conn, error) {
	paths := []string{primaryPath}
	const rootSocketPath = "/tmp/sherlog-0.sock"
	if primaryPath != rootSocketPath {
		paths = append(paths, rootSocketPath)
	}

	attempts := make([]string, 0, len(paths))
	for _, path := range paths {
		conn, err := net.Dial("unix", path)
		if err == nil {
			return conn, nil
		}
		attempts = append(attempts, fmt.Sprintf("%s (%v)", path, err))
	}

	return nil, errors.New(strings.Join(attempts, "; "))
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
	maxScroll := max(0, len(m.candidates)-1)
	if m.scroll > maxScroll {
		m.scroll = maxScroll
	}
}

func (m *Model) keepWhitelistSelectedVisible() {
	candidates := m.whitelistedCandidates()
	if len(candidates) == 0 {
		m.whitelistSelected = 0
		m.whitelistScroll = 0
		return
	}

	m.whitelistSelected = clamp(m.whitelistSelected, 0, len(candidates)-1)
	if m.whitelistSelected < m.whitelistScroll {
		m.whitelistScroll = m.whitelistSelected
	}
	for m.whitelistSelected >= m.whitelistScroll+visibleCandidateRows(m.height-2, m.whitelistScroll, len(candidates)) {
		m.whitelistScroll++
	}
	m.whitelistScroll = clamp(m.whitelistScroll, 0, len(candidates)-1)
}

func (m Model) whitelistedCandidates() []api.ProcessCandidate {
	if len(m.whitelistEntries) == 0 || len(m.allCandidates) == 0 {
		return nil
	}

	entries := make(map[string]struct{}, len(m.whitelistEntries))
	for _, name := range m.whitelistEntries {
		entries[name] = struct{}{}
	}

	candidates := make([]api.ProcessCandidate, 0, len(entries))
	for _, candidate := range m.allCandidates {
		if _, ok := entries[candidateName(candidate)]; ok {
			candidates = append(candidates, candidate)
		}
	}
	return sortedCandidatesByRisk(candidates)
}

func (m *Model) scrollDetail(delta int) {
	m.detailScroll += delta
	m.keepDetailScrollValid()
}

func (m *Model) keepDetailScrollValid() {
	contentWidth := max(0, max(1, m.width)-4)
	lineCount := len(m.detailLines(contentWidth))
	contentHeight := max(0, m.height-8)
	if m.mode == processDetailsView {
		lineCount = len(processDetailLines(m.selectedCandidate(), contentWidth))
		contentHeight = max(0, m.height-4)
	}
	maxScroll := maxDetailScroll(lineCount, contentHeight)
	m.detailScroll = clamp(m.detailScroll, 0, maxScroll)
}

func (m Model) detailLines(width int) []string {
	candidate := m.selectedCandidate()
	lines := []string{}
	return appendAllDetailItems(lines, detailItems(candidate), width)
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

func (m Model) hasProcessesBelow(rows int) bool {
	return m.scroll+rows < len(m.candidates)
}

func (m Model) selectedCandidate() api.ProcessCandidate {
	if len(m.candidates) == 0 {
		return api.ProcessCandidate{}
	}
	if m.selected < 0 || m.selected >= len(m.candidates) {
		return m.candidates[0]
	}
	return m.candidates[m.selected]
}

func sortedCandidatesByRisk(candidates []api.ProcessCandidate) []api.ProcessCandidate {
	sorted := append([]api.ProcessCandidate(nil), candidates...)
	slices.SortStableFunc(sorted, func(a, b api.ProcessCandidate) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		return a.Process.PID - b.Process.PID
	})
	return sorted
}

func sendWhitelistRequest(socketPath string, processName string) {
	conn, err := dialAPISocket(socketPath)
	if err != nil {
		return
	}
	defer conn.Close()
	fmt.Fprintln(conn, "POST /whitelist "+processName)
}

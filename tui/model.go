package tui

// Verwaltet den Zustand, die Navigation und die regelmäßigen Aktualisierungen der TUI.

import (
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

const (
	processRows  = 5
	refreshEvery = 2 * time.Second
)

type viewMode int

const (
	mainView viewMode = iota
	processDetailsView
	criticalWarningView
	whitelistView
)

type Model struct {
	visibleCandidates []api.ProcessCandidate
	selectedIndex     int
	candidateScroll   int
	detailScroll      int
	width             int
	height            int
	mode              viewMode
	socketPath        string
	connected         bool
	status            string
	lastUpdate        time.Time
	whitelist         *whitelistStore
	whitelistSelected int
	whitelistScroll   int
	allCandidates     []api.ProcessCandidate
}

type refreshMsg struct{}

func NewModel() Model {
	return newModel(newWhitelistStore(defaultWhitelistPath()))
}

func newModel(whitelist *whitelistStore) Model {
	return Model{
		width:      1,
		height:     1,
		socketPath: api.DefaultSocketPath(),
		status:     "offline: waiting for live data",
		whitelist:  whitelist,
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
	return fetchProcessesCmd(m.socketPath)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case refreshMsg:
		return m, fetchProcessesCmd(m.socketPath)
	case processResultMsg:
		m.allCandidates = msg.response.Candidates
		filtered := make([]api.ProcessCandidate, 0)
		for _, c := range msg.response.Candidates {
			if !m.whitelist.contains(candidateName(c)) {
				filtered = append(filtered, c)
			}
		}
		m.visibleCandidates = sortedCandidatesByRisk(filtered)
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
		return m.handleKeyMsg(msg)
	}

	return m, nil
}

func (m Model) handleKeyMsg(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "l":
		if m.mode == mainView && len(m.visibleCandidates) > 0 {
			name := candidateName(m.selectedCandidate())
			m.whitelist.add(name)
			go sendWhitelistRequest(m.socketPath, name)
		}
	case "w":
		if m.mode == mainView {
			m.mode = whitelistView
			m.whitelistSelected = 0
			m.whitelistScroll = 0
		} else if m.mode == whitelistView {
			m.mode = mainView
		}
	case "d":
		if m.mode == mainView && len(m.visibleCandidates) > 0 {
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
			m.whitelist.remove(name)
			m.keepWhitelistSelectedVisible()
		}
	case "esc":
		if m.mode == criticalWarningView || m.mode == processDetailsView {
			m.mode = mainView
			m.detailScroll = 0
		}
	case "up":
		if m.mode == criticalWarningView || m.mode == processDetailsView {
			m.scrollDetail(-1)
		} else if m.mode == whitelistView {
			if m.whitelistSelected > 0 {
				m.whitelistSelected--
				m.keepWhitelistSelectedVisible()
			}
		} else if m.selectedIndex > 0 {
			m.selectedIndex--
			m.detailScroll = 0
			m.keepSelectedVisible()
		}
	case "down":
		if m.mode == criticalWarningView || m.mode == processDetailsView {
			m.scrollDetail(1)
		} else if m.mode == whitelistView {
			if m.whitelistSelected < len(m.whitelistedCandidates())-1 {
				m.whitelistSelected++
				m.keepWhitelistSelectedVisible()
			}
		} else if m.selectedIndex < len(m.visibleCandidates)-1 {
			m.selectedIndex++
			m.detailScroll = 0
			m.keepSelectedVisible()
		}
	case "enter", "right":
		if m.mode == mainView && len(m.visibleCandidates) > 0 {
			m.mode = criticalWarningView
			m.detailScroll = 0
		}
	case "left", "delete", "backspace":
		if m.mode == criticalWarningView || m.mode == processDetailsView {
			m.mode = mainView
			m.detailScroll = 0
		}
	}

	return m, nil
}

func (m Model) View() string {
	width := max(1, m.width)
	switch m.mode {
	case processDetailsView:
		return m.renderFullProcessDetailsView(width)
	case criticalWarningView:
		return m.renderCriticalWarningView(width)
	case whitelistView:
		return m.renderWhitelistView(width)
	default:
		return m.renderMainView(width)
	}
}

func (m *Model) keepSelectedVisible() {
	if m.selectedIndex < m.candidateScroll {
		m.candidateScroll = m.selectedIndex
	}
	for m.selectedIndex >= m.candidateScroll+m.visibleDataRows() {
		m.candidateScroll++
	}
	if m.candidateScroll < 0 {
		m.candidateScroll = 0
	}
	maxScroll := max(0, len(m.visibleCandidates)-1)
	if m.candidateScroll > maxScroll {
		m.candidateScroll = maxScroll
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

func (m *Model) scrollDetail(delta int) {
	m.detailScroll += delta
	m.keepDetailScrollValid()
}

func (m *Model) keepDetailScrollValid() {
	contentWidth := max(0, max(1, m.width)-4)
	lineCount := len(m.criticalWarningLines(contentWidth))
	contentHeight := max(0, m.height-8)
	if m.mode == processDetailsView {
		lineCount = len(processDetailLines(m.selectedCandidate(), contentWidth))
		contentHeight = max(0, m.height-4)
	}
	maxScroll := maxDetailScroll(lineCount, contentHeight)
	m.detailScroll = clamp(m.detailScroll, 0, maxScroll)
}

func (m Model) criticalWarningLines(width int) []string {
	candidate := m.selectedCandidate()
	lines := []string{}
	return appendAllWarningSections(lines, warningSections(candidate), width)
}

func (m Model) visibleDataRows() int {
	rows := processRows
	if m.candidateScroll > 0 {
		rows--
	}
	if m.hasProcessesBelow(rows) {
		rows--
	}
	return max(1, rows)
}

func (m Model) hasProcessesBelow(rows int) bool {
	return m.candidateScroll+rows < len(m.visibleCandidates)
}

func (m Model) selectedCandidate() api.ProcessCandidate {
	if len(m.visibleCandidates) == 0 {
		return api.ProcessCandidate{}
	}
	if m.selectedIndex < 0 || m.selectedIndex >= len(m.visibleCandidates) {
		return m.visibleCandidates[0]
	}
	return m.visibleCandidates[m.selectedIndex]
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

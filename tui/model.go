package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

const (
	targetWidth  = 128
	targetHeight = 38
	minWidth     = 80
	minHeight    = 18
	processRows  = 5
	scoreBarSize = 12
	typeWidth    = 9
	riskWidth    = scoreBarSize + 7
)

type viewMode int

const (
	listView viewMode = iota
	detailView
)

type Model struct {
	candidates   []api.ProcessCandidate
	selected     int
	scroll       int
	detailScroll int
	width        int
	height       int
	mode         viewMode
}

type detailItem struct {
	label string
	info  string
	paths []string
}

func NewModel() Model {
	response := api.DummyProcessesResponse()
	return Model{
		candidates: response.Candidates,
		width:      1,
		height:     1,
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
		m.width = max(1, msg.Width)
		m.height = max(1, msg.Height)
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
			} else if m.selected < len(m.candidates)-1 {
				m.selected++
				m.detailScroll = 0
				m.keepSelectedVisible()
			}
		case "enter", "right":
			if m.mode == listView && len(m.candidates) > 0 {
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
	width := max(1, m.width)
	if m.mode == detailView {
		return m.renderDetailView(width)
	}
	return m.renderDashboard(width)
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

func (m *Model) scrollDetail(delta int) {
	m.detailScroll += delta
	m.keepDetailScrollValid()
}

func (m *Model) keepDetailScrollValid() {
	contentWidth := clamp(m.width, minWidth, targetWidth) - 4
	contentHeight := max(0, m.height-8)
	maxScroll := maxDetailScroll(len(m.detailLines(contentWidth)), contentHeight)
	m.detailScroll = clamp(m.detailScroll, 0, maxScroll)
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

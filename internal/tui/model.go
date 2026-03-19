package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nicovlr/codeclash/internal/agent"
)

type eventMsg agent.Event
type tickMsg time.Time
type doneMsg struct{}

type Model struct {
	panelA  Panel
	panelB  Panel
	center  CenterStats
	events  <-chan agent.Event
	width   int
	height  int
	done    bool
	result  string // final scorecard
}

func NewModel(nameA, nameB, challengeName string, events <-chan agent.Event) Model {
	return Model{
		panelA: NewPanel(nameA, true),
		panelB: NewPanel(nameB, false),
		center: NewCenterStats(challengeName),
		events: events,
	}
}

func (m *Model) SetResult(s string) {
	m.result = s
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.waitForEvent(),
		m.tickCmd(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		panelW := (m.width - 14) / 2
		m.panelA.Width = panelW
		m.panelA.Height = m.height - 2
		m.panelB.Width = panelW
		m.panelB.Height = m.height - 2
		m.center.Height = m.height - 2

	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("q", "ctrl+c"))) {
			return m, tea.Quit
		}

	case eventMsg:
		e := agent.Event(msg)
		if e.AgentName == m.panelA.Name {
			m.panelA.AddEvent(e)
		} else {
			m.panelB.AddEvent(e)
		}
		return m, m.waitForEvent()

	case doneMsg:
		m.done = true
		m.center.Done = true
		return m, nil

	case tickMsg:
		m.center.Tick()
		if m.done {
			return m, nil
		}
		return m, m.tickCmd()
	}

	return m, nil
}

func (m Model) View() string {
	if m.done && m.result != "" {
		return m.result + "\n\nPress q to quit."
	}

	panelW := (m.width - 14) / 2
	if panelW < 20 {
		panelW = 40
	}
	m.panelA.Width = panelW
	m.panelB.Width = panelW

	centerW := 12
	centerView := lipgloss.NewStyle().Width(centerW).Align(lipgloss.Center).Render(m.center.View())

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.panelA.View(),
		centerView,
		m.panelB.View(),
	)
}

func (m Model) waitForEvent() tea.Cmd {
	return func() tea.Msg {
		e, ok := <-m.events
		if !ok {
			return doneMsg{}
		}
		return eventMsg(e)
	}
}

func (m Model) tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

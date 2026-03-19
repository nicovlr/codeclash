package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/nicovlr/codeclash/internal/agent"
)

type Panel struct {
	Name      string
	Logs      []string
	MaxLogs   int
	Iteration int
	Tests     string
	Status    string
	Width     int
	Height    int
	IsLeft    bool
}

func NewPanel(name string, isLeft bool) Panel {
	return Panel{
		Name:    name,
		MaxLogs: 50,
		Status:  "Waiting...",
		Tests:   "-/-",
		IsLeft:  isLeft,
	}
}

func (p *Panel) AddEvent(e agent.Event) {
	var line string
	switch e.Kind {
	case agent.EventLog:
		line = LogStyle.Render(e.Message)
	case agent.EventCode:
		line = SuccessStyle.Render("  " + e.Message)
	case agent.EventBuild:
		line = LogStyle.Render("  " + e.Message)
	case agent.EventTest:
		line = SuccessStyle.Render("  " + e.Message)
	case agent.EventError:
		// Truncate long error messages for display
		msg := e.Message
		if len(msg) > 200 {
			msg = msg[:200] + "..."
		}
		line = ErrorStyle.Render("  " + msg)
	case agent.EventDone:
		line = SuccessStyle.Render(" " + e.Message)
		p.Status = "Done"
	}

	p.Logs = append(p.Logs, line)
	if len(p.Logs) > p.MaxLogs {
		p.Logs = p.Logs[len(p.Logs)-p.MaxLogs:]
	}

	if e.Iteration > 0 {
		p.Iteration = e.Iteration
	}
}

func (p Panel) View() string {
	nameStyle := AgentNameA
	borderStyle := PanelBorderA
	if !p.IsLeft {
		nameStyle = AgentNameB
		borderStyle = PanelBorderB
	}

	// Header
	header := nameStyle.Render(fmt.Sprintf(" %s ", strings.ToUpper(p.Name)))
	stats := StatLabel.Render("iter:") + StatValue.Render(fmt.Sprintf("%d", p.Iteration)) +
		"  " + StatLabel.Render("tests:") + StatValue.Render(p.Tests) +
		"  " + StatLabel.Render("status:") + StatValue.Render(p.Status)

	headerLine := lipgloss.JoinHorizontal(lipgloss.Top, header, "  ", stats)

	// Logs viewport
	contentHeight := p.Height - 4 // borders + header + stats
	if contentHeight < 1 {
		contentHeight = 10
	}

	logs := p.Logs
	if len(logs) > contentHeight {
		logs = logs[len(logs)-contentHeight:]
	}
	content := strings.Join(logs, "\n")

	// Pad to fill height
	lineCount := len(logs)
	if lineCount < contentHeight {
		content += strings.Repeat("\n", contentHeight-lineCount)
	}

	inner := lipgloss.JoinVertical(lipgloss.Left, headerLine, content)
	return borderStyle.Width(p.Width - 4).Render(inner)
}

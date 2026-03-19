package tui

import "github.com/charmbracelet/lipgloss"

var (
	ColorCyan    = lipgloss.Color("#00D4FF")
	ColorMagenta = lipgloss.Color("#FF00FF")
	ColorGreen   = lipgloss.Color("#00FF88")
	ColorRed     = lipgloss.Color("#FF4444")
	ColorYellow  = lipgloss.Color("#FFDD00")
	ColorDim     = lipgloss.Color("#666666")
	ColorWhite   = lipgloss.Color("#FFFFFF")
	ColorBg      = lipgloss.Color("#1a1a2e")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorWhite).
			Background(lipgloss.Color("#16213e")).
			Padding(0, 1).
			Align(lipgloss.Center)

	PanelBorderA = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorCyan).
			Padding(0, 1)

	PanelBorderB = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorMagenta).
			Padding(0, 1)

	AgentNameA = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorCyan)

	AgentNameB = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorMagenta)

	StatLabel = lipgloss.NewStyle().
			Foreground(ColorDim)

	StatValue = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Bold(true)

	LogStyle = lipgloss.NewStyle().
			Foreground(ColorDim)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorRed)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorGreen)

	TimerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorYellow)

	CenterBarStyle = lipgloss.NewStyle().
			Align(lipgloss.Center).
			Foreground(ColorWhite)
)

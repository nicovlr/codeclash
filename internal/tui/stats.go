package tui

import (
	"fmt"
	"time"
)

type CenterStats struct {
	ChallengeName string
	StartTime     time.Time
	Elapsed       time.Duration
	Done          bool
	Height        int
}

func NewCenterStats(name string) CenterStats {
	return CenterStats{
		ChallengeName: name,
		StartTime:     time.Now(),
	}
}

func (c *CenterStats) Tick() {
	if !c.Done {
		c.Elapsed = time.Since(c.StartTime)
	}
}

func (c CenterStats) View() string {
	timer := TimerStyle.Render(formatDuration(c.Elapsed))
	name := CenterBarStyle.Render(c.ChallengeName)

	status := "FIGHTING"
	if c.Done {
		status = "COMPLETE"
	}
	statusLine := CenterBarStyle.Render(status)

	return fmt.Sprintf("%s\n\n%s\n\n%s", name, timer, statusLine)
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", m, s)
}

package scoring

import (
	"fmt"
	"math"
	"time"
)

type Weights struct {
	Tests      float64
	Speed      float64
	Efficiency float64
	SelfHeal   float64
}

type Score struct {
	TestScore       float64
	SpeedScore      float64
	EfficiencyScore float64
	SelfHealScore   float64
	Composite       float64
}

func ComputeScore(m Metrics, timeLimit time.Duration, w Weights) Score {
	s := Score{}

	// Test score: passed/total * 100
	if m.TestsTotal > 0 {
		s.TestScore = float64(m.TestsPassed) / float64(m.TestsTotal) * 100
	}

	// Speed score: (1 - duration/timeLimit) * 100, clamped to [0, 100]
	if timeLimit > 0 {
		ratio := float64(m.Duration) / float64(timeLimit)
		s.SpeedScore = math.Max(0, (1-ratio)*100)
	}

	// Efficiency score: inverse of tokens used
	s.EfficiencyScore = math.Max(0, 100-float64(m.TokensUsed)/1000)

	// Self-heal score
	if m.ErrorsHit > 0 {
		s.SelfHealScore = float64(m.SelfHealed) / float64(m.ErrorsHit) * 100
	} else {
		s.SelfHealScore = 100 // No errors = perfect
	}

	// Composite
	s.Composite = s.TestScore*w.Tests + s.SpeedScore*w.Speed + s.EfficiencyScore*w.Efficiency + s.SelfHealScore*w.SelfHeal

	return s
}

func FormatScorecard(nameA string, mA Metrics, sA Score, nameB string, mB Metrics, sB Score) string {
	winner := nameA
	if sB.Composite > sA.Composite {
		winner = nameB
	}
	if sA.Composite == sB.Composite {
		winner = "TIE"
	}

	return fmt.Sprintf(`
╔══════════════════════════════════════════════════════════════╗
║                     CODECLASH RESULTS                       ║
╠══════════════════════════════════════════════════════════════╣
║  %-14s │  %-14s                       ║
╠══════════════════════════════════════════════════════════════╣
║  Tests:   %3.0f/100       │  Tests:   %3.0f/100                ║
║  Speed:   %3.0f/100       │  Speed:   %3.0f/100                ║
║  Effic:   %3.0f/100       │  Effic:   %3.0f/100                ║
║  Heal:    %3.0f/100       │  Heal:    %3.0f/100                ║
║  ─────────────────  │  ─────────────────               ║
║  TOTAL:   %5.1f       │  TOTAL:   %5.1f                   ║
╠══════════════════════════════════════════════════════════════╣
║  Duration: %-8s  │  Duration: %-8s               ║
║  Tokens:   %-8d  │  Tokens:   %-8d               ║
║  Cost:     $%-7.4f  │  Cost:     $%-7.4f               ║
║  Iters:    %-8d  │  Iters:    %-8d               ║
╠══════════════════════════════════════════════════════════════╣
║              WINNER: %-20s                ║
╚══════════════════════════════════════════════════════════════╝
`,
		nameA, nameB,
		sA.TestScore, sB.TestScore,
		sA.SpeedScore, sB.SpeedScore,
		sA.EfficiencyScore, sB.EfficiencyScore,
		sA.SelfHealScore, sB.SelfHealScore,
		sA.Composite, sB.Composite,
		mA.Duration.Round(time.Second), mB.Duration.Round(time.Second),
		mA.TokensUsed, mB.TokensUsed,
		mA.EstCost, mB.EstCost,
		mA.Iterations, mB.Iterations,
		winner,
	)
}

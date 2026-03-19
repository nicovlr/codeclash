package scoring

import (
	"math"
	"time"

	"github.com/nicovlr/codeclash/internal/agent"
)

type Metrics struct {
	AgentName    string
	TestsPassed  int
	TestsTotal   int
	Duration     time.Duration
	Iterations   int
	TokensUsed   int
	InputTokens  int
	OutputTokens int
	ErrorsHit    int
	SelfHealed   int
	EstCost      float64
}

func CollectMetrics(r agent.AgentResult) Metrics {
	m := Metrics{
		AgentName:    r.AgentName,
		TestsPassed:  r.TestsPassed,
		TestsTotal:   r.TestsTotal,
		Duration:     r.Duration,
		Iterations:   r.Iterations,
		TokensUsed:   r.TokensUsed,
		InputTokens:  r.InputTokens,
		OutputTokens: r.OutputTokens,
		ErrorsHit:    r.ErrorsHit,
		SelfHealed:   r.SelfHealed,
	}
	m.EstCost = estimateCost(r.AgentName, r.InputTokens, r.OutputTokens)
	return m
}

func estimateCost(agentName string, input, output int) float64 {
	// Approximate pricing per 1M tokens
	var inRate, outRate float64
	switch agentName {
	case "claude":
		inRate = 3.0   // $3/M input
		outRate = 15.0  // $15/M output
	case "gpt4":
		inRate = 2.5   // $2.50/M input
		outRate = 10.0  // $10/M output
	default:
		inRate = 5.0
		outRate = 15.0
	}
	return math.Round((float64(input)*inRate/1_000_000+float64(output)*outRate/1_000_000)*10000) / 10000
}

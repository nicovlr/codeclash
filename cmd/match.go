package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/nicovlr/codeclash/internal/agent"
	"github.com/nicovlr/codeclash/internal/arena"
	"github.com/nicovlr/codeclash/internal/config"
	"github.com/nicovlr/codeclash/internal/scoring"
	"github.com/nicovlr/codeclash/internal/tui"
	"github.com/spf13/cobra"
)

var matchCmd = &cobra.Command{
	Use:   "match",
	Short: "Start a head-to-head AI coding match",
	Long:  "Pit two AI agents against each other on a coding challenge in a split-screen TUI.",
	RunE:  runMatch,
}

var (
	flagAgentA    string
	flagAgentB    string
	flagChallenge string
)

func init() {
	matchCmd.Flags().StringVar(&flagAgentA, "a", "", "First agent (claude, gpt4)")
	matchCmd.Flags().StringVar(&flagAgentB, "b", "", "Second agent (claude, gpt4)")
	matchCmd.Flags().StringVar(&flagChallenge, "challenge", "", "Challenge name")
	matchCmd.MarkFlagRequired("a")
	matchCmd.MarkFlagRequired("b")
	matchCmd.MarkFlagRequired("challenge")
	rootCmd.AddCommand(matchCmd)
}

func runMatch(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	// Validate API keys
	keyA, err := cfg.KeyForAgent(flagAgentA)
	if err != nil {
		return err
	}
	keyB, err := cfg.KeyForAgent(flagAgentB)
	if err != nil {
		return err
	}

	// Load challenge
	ch, err := arena.LoadChallenge(flagChallenge)
	if err != nil {
		return fmt.Errorf("challenge error: %w", err)
	}

	// Create agents
	clientA, err := agent.NewAgent(flagAgentA, keyA)
	if err != nil {
		return err
	}
	clientB, err := agent.NewAgent(flagAgentB, keyB)
	if err != nil {
		return err
	}

	// Create arena
	ar := arena.New(ch, clientA, clientB)
	ctx := context.Background()

	// Create TUI model
	model := tui.NewModel(flagAgentA, flagAgentB, ch.Name, ar.Events)

	// Run arena in background
	resultCh := make(chan arena.MatchResult, 1)
	go func() {
		resultCh <- ar.Run(ctx)
	}()

	// Run TUI
	p := tea.NewProgram(&model, tea.WithAltScreen())

	// Wait for arena to finish, then compute scores and update TUI
	go func() {
		result := <-resultCh

		timeLimit := time.Duration(ch.TimeLimit) * time.Second
		weights := scoring.Weights{
			Tests:      ch.Weights.Tests,
			Speed:      ch.Weights.Speed,
			Efficiency: ch.Weights.Efficiency,
			SelfHeal:   ch.Weights.SelfHeal,
		}

		metricsA := scoring.CollectMetrics(result.ResultA)
		metricsB := scoring.CollectMetrics(result.ResultB)
		scoreA := scoring.ComputeScore(metricsA, timeLimit, weights)
		scoreB := scoring.ComputeScore(metricsB, timeLimit, weights)

		scorecard := scoring.FormatScorecard(
			flagAgentA, metricsA, scoreA,
			flagAgentB, metricsB, scoreB,
		)

		model.SetResult(scorecard)
	}()

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
		os.Exit(1)
	}

	return nil
}

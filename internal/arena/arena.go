package arena

import (
	"context"
	"os"
	"sync"

	"github.com/nicovlr/codeclash/internal/agent"
)

type Arena struct {
	Challenge *Challenge
	AgentA    agent.LLMClient
	AgentB    agent.LLMClient
	Events    chan agent.Event
}

type MatchResult struct {
	ResultA agent.AgentResult
	ResultB agent.AgentResult
}

func New(ch *Challenge, a, b agent.LLMClient) *Arena {
	return &Arena{
		Challenge: ch,
		AgentA:    a,
		AgentB:    b,
		Events:    make(chan agent.Event, 100),
	}
}

func (a *Arena) Run(ctx context.Context) MatchResult {
	dirA, _ := os.MkdirTemp("", "codeclash-a-*")
	dirB, _ := os.MkdirTemp("", "codeclash-b-*")

	// Write starter files
	for name, content := range a.Challenge.Files {
		writeFile(dirA, name, content)
		writeFile(dirB, name, content)
	}

	var wg sync.WaitGroup
	var resultA, resultB agent.AgentResult

	prompt := a.Challenge.Prompt

	wg.Add(2)
	go func() {
		defer wg.Done()
		resultA = agent.RunLoop(ctx, a.AgentA, dirA, prompt,
			a.Challenge.SetupCmd, a.Challenge.BuildCmd, a.Challenge.TestCmd,
			a.Challenge.TestCount, a.Events)
	}()
	go func() {
		defer wg.Done()
		resultB = agent.RunLoop(ctx, a.AgentB, dirB, prompt,
			a.Challenge.SetupCmd, a.Challenge.BuildCmd, a.Challenge.TestCmd,
			a.Challenge.TestCount, a.Events)
	}()

	wg.Wait()
	close(a.Events)

	// Cleanup
	os.RemoveAll(dirA)
	os.RemoveAll(dirB)

	return MatchResult{ResultA: resultA, ResultB: resultB}
}

func writeFile(dir, name, content string) {
	path := dir + "/" + name
	os.MkdirAll(dir, 0755)
	os.WriteFile(path, []byte(content), 0644)
}

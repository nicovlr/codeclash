package agent

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type EventKind int

const (
	EventLog EventKind = iota
	EventCode
	EventBuild
	EventTest
	EventError
	EventDone
)

type Event struct {
	AgentName string
	Kind      EventKind
	Message   string
	Iteration int
}

type AgentResult struct {
	AgentName       string
	TestsPassed     int
	TestsTotal      int
	Duration        time.Duration
	Iterations      int
	TokensUsed      int
	InputTokens     int
	OutputTokens    int
	ErrorsHit       int
	SelfHealed      int
	Err             error
}

type LLMClient interface {
	Name() string
	Call(ctx context.Context, messages []Message) (string, int, int, error) // response, inputTokens, outputTokens, error
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func NewAgent(name, apiKey string) (LLMClient, error) {
	switch name {
	case "claude":
		return NewAnthropicClient(apiKey), nil
	case "gpt4":
		return NewOpenAIClient(apiKey), nil
	default:
		return nil, fmt.Errorf("unknown agent: %s", name)
	}
}

func RunLoop(ctx context.Context, client LLMClient, workDir string, prompt string, setupCmd, buildCmd, testCmd string, testCount int, events chan<- Event) AgentResult {
	name := client.Name()
	result := AgentResult{AgentName: name, TestsTotal: testCount}
	maxIter := 10
	cmdTimeout := 60 * time.Second

	start := time.Now()

	messages := []Message{
		{Role: "system", Content: "You are an expert programmer. Write complete, working code. When creating files, prefix each code block with the filename like: `filename.js`\n```\ncode here\n```\nWrite ALL necessary files to make the project work."},
		{Role: "user", Content: prompt},
	}

	// Run setup command if provided
	if setupCmd != "" {
		send(events, Event{AgentName: name, Kind: EventLog, Message: "Running setup..."})
		runShellCmd(ctx, workDir, setupCmd, cmdTimeout)
	}

	for i := 0; i < maxIter; i++ {
		result.Iterations = i + 1

		send(events, Event{AgentName: name, Kind: EventLog, Message: fmt.Sprintf("Iteration %d: calling API...", i+1), Iteration: i + 1})

		// Call API
		resp, inTok, outTok, err := client.Call(ctx, messages)
		result.InputTokens += inTok
		result.OutputTokens += outTok
		result.TokensUsed += inTok + outTok

		if err != nil {
			result.Err = err
			send(events, Event{AgentName: name, Kind: EventError, Message: fmt.Sprintf("API error: %v", err)})
			break
		}

		// Parse and write code blocks
		blocks := ParseCodeBlocks(resp)
		if len(blocks) > 0 {
			for _, b := range blocks {
				if b.Filename == "" {
					continue
				}
				fpath := filepath.Join(workDir, b.Filename)
				os.MkdirAll(filepath.Dir(fpath), 0755)
				os.WriteFile(fpath, []byte(b.Content), 0644)
				send(events, Event{AgentName: name, Kind: EventCode, Message: fmt.Sprintf("Wrote %s", b.Filename), Iteration: i + 1})
			}
		}

		// Build
		if buildCmd != "" {
			send(events, Event{AgentName: name, Kind: EventBuild, Message: "Building...", Iteration: i + 1})
			buildOut, buildErr := runShellCmd(ctx, workDir, buildCmd, cmdTimeout)
			if buildErr != nil {
				result.ErrorsHit++
				errMsg := fmt.Sprintf("Build failed:\n%s\n%s", buildOut, buildErr)
				send(events, Event{AgentName: name, Kind: EventError, Message: errMsg, Iteration: i + 1})
				messages = append(messages,
					Message{Role: "assistant", Content: resp},
					Message{Role: "user", Content: fmt.Sprintf("Build failed with error:\n%s\n\nFix the code and try again.", truncate(errMsg, 2000))},
				)
				result.SelfHealed++
				continue
			}
		}

		// Test
		send(events, Event{AgentName: name, Kind: EventTest, Message: "Running tests...", Iteration: i + 1})
		testOut, testErr := runShellCmd(ctx, workDir, testCmd, cmdTimeout)

		passed := countTestsPassed(testOut, testCount)
		result.TestsPassed = passed

		if testErr != nil || passed < testCount {
			result.ErrorsHit++
			errMsg := fmt.Sprintf("Tests: %d/%d passed\nOutput:\n%s", passed, testCount, testOut)
			send(events, Event{AgentName: name, Kind: EventError, Message: errMsg, Iteration: i + 1})

			if i < maxIter-1 {
				messages = append(messages,
					Message{Role: "assistant", Content: resp},
					Message{Role: "user", Content: fmt.Sprintf("Tests failed (%d/%d passed):\n%s\n\nFix the code and try again.", passed, testCount, truncate(testOut+"\n"+fmt.Sprint(testErr), 2000))},
				)
				result.SelfHealed++
				continue
			}
		} else {
			send(events, Event{AgentName: name, Kind: EventTest, Message: fmt.Sprintf("All %d tests passed!", testCount), Iteration: i + 1})
			break
		}
	}

	result.Duration = time.Since(start)
	send(events, Event{AgentName: name, Kind: EventDone, Message: fmt.Sprintf("Finished in %s", result.Duration.Round(time.Second))})
	return result
}

func runShellCmd(ctx context.Context, dir, command string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = dir

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	return buf.String(), err
}

func countTestsPassed(output string, total int) int {
	output = strings.ToLower(output)
	// Common test output patterns
	passed := 0
	for i := total; i >= 0; i-- {
		patterns := []string{
			fmt.Sprintf("%d passing", i),
			fmt.Sprintf("%d passed", i),
			fmt.Sprintf("tests passed: %d", i),
			fmt.Sprintf("%d tests passed", i),
		}
		for _, p := range patterns {
			if strings.Contains(output, p) {
				return i
			}
		}
	}
	// If all tests pass with no failure indication
	if (strings.Contains(output, "ok") || strings.Contains(output, "pass")) && !strings.Contains(output, "fail") {
		return total
	}
	return passed
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "\n... (truncated)"
}

func send(ch chan<- Event, e Event) {
	select {
	case ch <- e:
	default:
	}
}

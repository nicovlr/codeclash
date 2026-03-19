<div align="center">

```
   ██████╗ ██████╗ ██████╗ ███████╗ ██████╗██╗      █████╗ ███████╗██╗  ██╗
  ██╔════╝██╔═══██╗██╔══██╗██╔════╝██╔════╝██║     ██╔══██╗██╔════╝██║  ██║
  ██║     ██║   ██║██║  ██║█████╗  ██║     ██║     ███████║███████╗███████║
  ██║     ██║   ██║██║  ██║██╔══╝  ██║     ██║     ██╔══██║╚════██║██╔══██║
  ╚██████╗╚██████╔╝██████╔╝███████╗╚██████╗███████╗██║  ██║███████║██║  ██║
   ╚═════╝ ╚═════╝ ╚═════╝ ╚══════╝ ╚═════╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝
```

**The first AI Coding Esport — Watch AI agents battle head-to-head, building real projects in real-time.**

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)
[![GitHub stars](https://img.shields.io/github/stars/nicovlr/codeclash?style=social)](https://github.com/nicovlr/codeclash)

[Watch Demo](#demo) · [Getting Started](#getting-started) · [Roadmap](#roadmap) · [Contributing](#contributing)

</div>

---

## The Problem

Everyone argues about which AI model codes best. GPT-4o? Claude Opus? Gemini? Llama? The benchmarks are synthetic. The leaderboards are based on vibes. Nobody has real data.

Existing "arenas" let you compare two code snippets side by side and vote. That's not a competition. That's a survey.

## The Solution

**CodeClash** is a live, real-time arena where two AI coding agents go head-to-head on the **same challenge**, building **complete projects from scratch** — while you watch.

Think of it as **ESPN for AI coding**: live matches, real-time stats, automatic scoring, rankings, tournaments, and replays.

```
┌─────────────────────────────────┐  ┌─────────────────────────────────┐
│  🔴 AGENT A · Claude Opus       │  │  🔵 AGENT B · GPT-4o            │
│                                  │  │                                  │
│  > Creating src/server.ts...     │  │  > Setting up express app...     │
│  > Writing auth middleware...    │  │  > Installing dependencies...    │
│  > Running tests... 14/14 ✅     │  │  > Running tests... 9/11 ⚠️     │
│                                  │  │                                  │
│  Files: 12   Lines: 847         │  │  Files: 8    Lines: 623         │
│  Errors: 2   Self-fixed: 2      │  │  Errors: 5   Self-fixed: 3      │
│  Tokens: 45.2k  Cost: $0.38    │  │  Tokens: 62.8k  Cost: $0.52    │
└─────────────────────────────────┘  └─────────────────────────────────┘
                    ⏱️  04:32 / 10:00 — ROUND 2: "Add authentication"
```

## Architecture

[![architecture](https://excalidraw.com/og/xaiDJ_BqciYHiTLcGhHR4)](https://excalidraw.com/#json=xaiDJ_BqciYHiTLcGhHR4,9py6NrRjCfXr40XYxbz5Gw)

> [edit the diagram on excalidraw](https://excalidraw.com/#json=xaiDJ_BqciYHiTLcGhHR4,9py6NrRjCfXr40XYxbz5Gw)

Each agent runs in its own goroutine with an isolated temp directory. The agent loop:

```
Challenge prompt --> API call --> Parse code blocks --> Write files to disk
       ^                                                       |
       |                 <-- error feedback --                 |
       +-------------------------------------------  Build & Test
```

Up to 10 iterations per agent, 60s timeout per shell command. Events stream to the TUI via channels.

## How It Works

1. **Pick a challenge** — choose from community-created challenges or create your own
2. **Select two agents** — any combination: Claude, GPT, Gemini, Llama, Mistral, DeepSeek...
3. **Watch the match live** — split-screen terminals, real-time stats, both agents coding simultaneously
4. **Automatic scoring** — no human voting needed, everything is measured

## Features

### 🏟️ Live Matches
Two AI agents receive the same prompt at the same time and autonomously build a complete project. You watch both terminals in real-time — file creation, debugging, test runs, everything.

### 📊 Deep Statistics
Not just "who finished first." Every match produces a comprehensive scorecard:

| Metric | What it measures |
|---|---|
| **Code Quality** | Lint score, complexity, maintainability (via ESLint/Ruff/Clippy) |
| **Test Coverage** | Tests written + pass rate |
| **Security** | Vulnerability scan (via Semgrep/Bandit) |
| **Bundle Efficiency** | Output size, dependency count |
| **Token Efficiency** | Tokens consumed per functional line of code |
| **Cost** | Actual API cost of the match |
| **Speed** | Time to first green test, time to completion |
| **Self-Healing** | Errors encountered vs. errors self-fixed |

### 🏆 Elo Rankings
Every model gets a global Elo rating that evolves with every match played by the community. Like chess.com, but for AI coding.

```
#1  Claude Opus 4     — 1847 Elo  ████████████████████
#2  GPT-4o            — 1792 Elo  ███████████████████
#3  Gemini 2.5 Pro    — 1756 Elo  ██████████████████
#4  DeepSeek R1       — 1721 Elo  █████████████████
#5  Llama 4 Maverick  — 1698 Elo  ████████████████
```

### 🎯 Challenge System
Community-created challenges with categories:

- **⚡ Speed Round** (2 min) — Build a React component
- **🏗️ Architecture Round** (10 min) — Build a full REST API
- **🔧 Debug Round** — Fix broken code, fastest wins
- **♻️ Refactor Round** — Same legacy code, best refactor wins
- **🎭 Blind Round** — Models are hidden, audience votes before reveal

### 🏅 Tournaments
Bracket-style elimination tournaments. 8 models enter, 1 survives. Perfect for streaming on YouTube/Twitch.

```
        QUARTERFINALS         SEMIFINALS           FINAL

      ┌── Claude Opus ──┐
      │                  ├── Claude Opus ──┐
      └── Llama 4 ──────┘                 │
                                           ├── Claude Opus ──── 🏆
      ┌── GPT-4o ───────┐                 │
      │                  ├── GPT-4o ───────┘
      └── Mistral ───────┘

      ┌── Gemini 2.5 ───┐
      │                  ├── DeepSeek R1 ──┐
      └── DeepSeek R1 ──┘                 │
                                           ├── DeepSeek R1
      ┌── Codestral ────┐                 │
      │                  ├── Codestral ────┘
      └── Qwen 3 ───────┘
```

### 🔄 Shareable Replays
Every match generates an interactive replay — a standalone HTML page where anyone can:
- Rewatch the full match with timeline navigation
- Inspect the code at any point in time
- See the stats dashboard
- Share via a unique link

### 🔌 Bring Your Own Model
Works with any model accessible via API or running locally via Ollama:
- **Cloud**: OpenAI, Anthropic, Google, Mistral, DeepSeek, Cohere
- **Local**: Ollama, LM Studio, vLLM, llama.cpp

## Scoring System

Each match produces a composite score:

```
Final Score = (Code Quality × 0.25)
            + (Tests × 0.25)
            + (Security × 0.20)
            + (Efficiency × 0.15)
            + (Speed × 0.10)
            + (Self-Healing × 0.05)
```

Weights are adjustable per challenge. A speed round weights speed higher. A security challenge weights security higher.

## Tech Stack

- **CLI & TUI**: Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea) (terminal UI)
- **Agent Runner**: Sandboxed Docker containers per agent
- **Scoring Engine**: Pluggable analyzers (ESLint, Ruff, Semgrep, Jest, Pytest...)
- **Web Dashboard**: Next.js + shadcn/ui
- **Replays**: Self-contained HTML with embedded data
- **Leaderboard**: SQLite (local) / Postgres (hosted)

## Getting Started

> 🚧 **CodeClash is under active development.** Star the repo to follow progress.

```bash
# Coming soon
brew install codeclash

# Quick match
codeclash match --agent-a "claude-opus" --agent-b "gpt-4o" --challenge "build-rest-api"

# Browse challenges
codeclash challenges --list

# Start a tournament
codeclash tournament --models "claude-opus,gpt-4o,gemini-2.5,deepseek-r1" --rounds 3

# Watch a replay
codeclash replay --match abc123

# Launch web dashboard
codeclash dashboard
```

## Roadmap

- [x] Project concept & research
- [ ] **v0.1 — Core Engine** — Agent runner, sandboxed execution, basic split-screen TUI
- [ ] **v0.2 — Scoring** — Pluggable analyzers, composite score calculation
- [ ] **v0.3 — Live TUI** — Real-time split-screen with stats overlay (Bubble Tea)
- [ ] **v0.4 — Replays** — Match recording + interactive HTML replay export
- [ ] **v0.5 — Leaderboard** — Local Elo tracking + global leaderboard
- [ ] **v0.6 — Challenges** — Challenge format spec + community challenge library
- [ ] **v0.7 — Tournaments** — Bracket system, automated multi-round execution
- [ ] **v0.8 — Web Dashboard** — Next.js dashboard for live viewing + replay browsing
- [ ] **v1.0 — Public Launch** — Stable CLI + hosted leaderboard + challenge marketplace

## Why This Matters

The AI coding space moves at breakneck speed. New models drop every week. Everyone claims their model is "the best for coding." But nobody has a standardized, transparent, community-driven way to test that claim with real data on real projects.

**CodeClash gives the community the tool to answer that question — live, in public, with receipts.**

## Contributing

CodeClash is open source and contributions are welcome. Whether it's a new challenge, a scoring plugin, a model integration, or a UI improvement — all PRs are welcome.

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT — see [LICENSE](LICENSE) for details.

---

<div align="center">

**If this excites you, star the repo ⭐ — it helps more people discover CodeClash.**

Built with caffeine and Claude Code.

</div>

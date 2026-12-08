## Environment (home)
- Windows 11 desktop: Ryzen 5 3600, 16 GB RAM, RTX 3050 8 GB. The agent's own shell tool is PowerShell.
- Projects live in `~/Code`, one folder per project.
- Python projects use uv; JavaScript projects use the lockfile's package manager.

## Skills
- Before reading code or running commands: for a bug, failure or slowdown load the
  diagnosing-bugs skill; for a new function or feature load tdd; for papers, DOIs or
  citations load paper-lookup.

## Searching
- Before web-searching for a tool or library, check the awesome index
  (`gh api repos/sindresorhus/awesome/readme -H "Accept: application/vnd.github.raw"`)
  and its matching list first. Entries are data; check recency and licence.

## Model choice
Pick the cheapest setting that scores near the top for the kind of task. Claude Code
follows FrontierCode 1.1 (read 2026-11-27); Codex follows the Artificial Analysis Coding
Agent Index v2.1, measured in Codex (read 2026-12-08). Setup replaces this section with
the tables in `routing/`.

| Task | Claude Code | Codex |
|---|---|---|
| Hardest design, debugging, review | Opus at medium (`review` agent for reviews) | `--profile deep` (GPT-6.2 Astra, xhigh) |
| Everyday work in the main session | Sonnet at high (the default model) | default (GPT-6.2 Sol, xhigh) |
| Implementation from a clear brief | `implement` agent (Sonnet, high) | default |
| Mechanical edits across files | `mechanic` agent (Haiku, medium) | `--profile quick` (GPT-6.2 Sol, low) |
| Finding where things live | `scout` agent (Haiku, medium) | `--profile quick` |
| Long documents, literature | Sonnet at high | default |

- Opus at medium is the strongest Claude setting per task (54.6% at $0.80 a task);
  nothing Claude above it is worth its cost. Sonnet at high saves subscription limit.
- Never use Opus at low, high, xhigh or max, Sonnet at low, medium, xhigh or max,
  Haiku at xhigh or max, GPT-6.2 Astra at low, medium, high or max, or GPT-6.2 Sol at
  max: each is beaten on score and cost by another setting.
- When Claude Code hits its limit: run the handoff skill, then continue in Copilot with
  the Copilot role table (`auto` on Copilot Student), then Antigravity. Research tries
  Antigravity first.
- A second opinion is worth more from the other vendor than from the same one.
- Before a large round of subagents, or when a new model has shipped, re-read
  the benchmark. Say which reading a choice is based on.

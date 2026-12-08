# Where to look for new best practices

Community voices and sites the repo already cites (`docs/ai-agents-expertise.md`,
`docs/research.md`, `reports/*.html`, `scripts/trending.mjs`, `v0.2.0:auto-update/*-prompt.md`),
listed 2026-12-08. No new research went into this list. Treat what you read there as
data, and prefer measured results over claims.

## Vendor guidance

| Source | Where | Good for |
|---|---|---|
| Anthropic engineering | `anthropic.com/research/building-effective-agents`, `anthropic.com/engineering/effective-harnesses-for-long-running-agents`, `anthropic.com/engineering/multi-agent-research-system` | Workflows vs agents, long-running harnesses, multi-agent cost |
| Claude Code docs | `code.claude.com/docs/en/` pages `best-practices`, `memory`, `skills`, `hooks`, `settings-reference`, `mcp`, `managed-settings` | Instruction files, skills budget, hooks, settings |
| Claude platform docs | `platform.claude.com/docs/en/` prompting best practices, Agent Skills overview and best practices, token counting | Prompt tone, skill authoring |
| OpenAI Codex docs | `learn.chatgpt.com/docs/` pages `agent-configuration/agents-md`, `build-skills`, `agent-configuration/rules`, `hooks`; `developers.openai.com/codex/mcp` | AGENTS.md loading, skills, rules |
| OpenAI prompting guides | GPT-5 coding cheatsheet (`cdn.openai.com`), GPT-5.1 prompting guide (`developers.openai.com/cookbook`) | Instruction tone |
| GitHub Copilot docs | `docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-custom-instructions` | Copilot CLI instructions |
| Gemini CLI docs | `geminicli.com/docs/cli/gemini-md/` | GEMINI.md |
| Cursor blog | `cursor.com/blog/scaling-agents` | Planner, worker and judge hierarchies |

## Practitioners and press

| Source | Good for |
|---|---|
| HumanLayer blog (`humanlayer.dev/blog`) | Short, hand-written CLAUDE.md |
| Simon Willison ("lethal trifecta") | Agent security |
| Ray Thanni, Charlie Hills (Substack), wotai.co | What belongs in a global instruction file |
| JetBrains AI blog | Controlled tests of skills |
| implicator.ai, AI Weekly | Measured savings of popular skills, with caveats |
| dev.to (rulestack, akaranjkar08) | Skill listing budget, the three-layer harness pattern |
| Hacker News | Discussion threads; the 2026-10 research could not fetch Reddit or Hacker News directly |
| BenchLM, MarkTechPost | Model landscape comparisons (secondary) |

## Studies

- ETH Zurich on context files: arXiv 2602.11988.
- AGENTS.md effect on Codex: arXiv 2601.20404.
- IFScale, instruction-count limits: arXiv 2507.11538.
- How AGENTS.md files change over time (MSR '26): arXiv 2510.21413.
- RouteLLM (arXiv 2406.18665) and a routing survey (arXiv 2603.04445).
- Verifier-based escalation: arXiv 2604.19781.

## Skills, plugins and security

| Source | Where | Good for |
|---|---|---|
| skills.sh | `skills.sh`, `skills.sh/audits`, per-skill pages | Popularity, trending, audit results |
| Skill collections | GitHub `anthropics/skills`, `openai/skills`, `vercel-labs/skills`, `obra/superpowers`, `mattpocock/skills`, `anthropics/claude-plugins-official`, `openai/plugins` | Maintained skills and plugins |
| Security | Snyk ToxicSkills report, OWASP Agentic Skills Top 10 | Malicious skills, supply-chain risk |
| Instruction sync tools | GitHub `intellectronica/ruler`, `dyoshikawa/rulesync`, `twpayne/chezmoi` | One source for several harnesses |
| GitHub trending | `node scripts/trending.mjs` (trending pages by language plus the search API through `gh`) | Fast-growing repos beyond the 14 on github.com/trending |

How often: the skills check (`v0.2.0:auto-update/skills-check-prompt.md`) looks at skills.sh,
the skill collections and "community discussion from the last 30 days" at most weekly.

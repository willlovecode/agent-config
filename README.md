# agent-config

What I know about working with coding agents, kept current: which model and effort to
use for which job in each harness (Claude Code, Codex, GitHub Copilot CLI, Gemini CLI),
how to make a harness spend its tokens well, and my agent setup itself (instructions,
subagents, skills, guards). There is no program to run: a coding agent reads these files
and sets up or updates a machine by hand, so it works where no downloaded executable
may run.

The terminal look and shell setup live in a separate repo,
[terminal-config](https://github.com/willlovecode/terminal-config).

## Use it

On a new machine, start the harness there and give it:
```
Read https://raw.githubusercontent.com/willlovecode/agent-config/master/SETUP.md and follow it. Show me your plan first and wait for my OK.
```
To update a machine later, the same with `SYNC.md`. To ask a question, point the agent
at the file below that answers it.

## Map

| Path | Holds |
|---|---|
| `SETUP.md`, `SYNC.md` | Briefs for an agent setting up or updating a machine |
| `routing/` | Which model and effort per role, per harness, with the method (`README.md`), plans and fallbacks (`plans.md`), sources, and dated raw readings (`data/`) |
| `practices/` | How to use each harness efficiently, and whose advice to follow |
| `harness/` | Where each harness keeps its files and how to build and merge them (`common.md` first) |
| `base/AGENTS.md` | Instructions every machine gets; `base/shell-rules.json` the rule for the shell I use |
| `profiles/` | Per machine kind (`home`, `work`, `cloud`): extra instructions, chosen items, harness settings |
| `catalog/` | Every skill, hook, plugin and MCP server considered, with when to use it and why |
| `packs/` | Vendored skills and the subagents (`packs/core/agents/`), pinned in `skills/baseline.json` |
| `enforcement/` | Git guard and stop-check hooks (Node), Codex rules |
| `checks/` | Repo checks: instruction size budget, hook tests, skill pins |
| `update/routine.md` | The prompt for the weekly agent that refreshes `routing/` and `practices/` |
| `docs/` | Research notes and dossiers behind the choices |

## Keeping it current

A scheduled agent runs `update/routine.md` once a week: it reads FrontierCode, vendor
release notes and price pages, and the sources in `practices/sources.md`, and opens a pull
request when a pick or a number changes. Artificial Analysis has no public API and
renders its numbers in the browser, so its charts are read by hand from screenshots;
the routine says when a new reading is due.

## Checks

```bash
node checks/budget.mjs
node checks/test-hooks.mjs
node checks/validate-skills.mjs
```
CI runs them on every push.

## History

Until December 2026 this repo was `agtk`, a Go program that installed the setup. It is
gone because it could not run on locked-down machines; its install logic lives on as the
rules in `harness/`. The last release is tag `v0.2.0`.

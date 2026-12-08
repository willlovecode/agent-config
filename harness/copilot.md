# GitHub Copilot CLI

Read `harness/common.md` first: backups, merge rules, skills and the git guard are
described there once. This is the harness of the locked-down work laptop: no downloaded
program may run there, so everything below is file copies, edits and `copilot` itself.

## Detect

- `copilot --version` prints a version: installed.
- VS Code installs a `copilot` shim that only offers to install the CLI. If its output
  says "was not found", Copilot CLI is not installed.
- Copilot is opt-in: configure it only when it is installed or I name it.

## Where things go

`~` is `%USERPROFILE%` on Windows, `$HOME` on Linux and macOS. agtk used the same
folders on every OS.

| Piece | Path |
|---|---|
| Instructions | `~/.copilot/instructions/agtk.instructions.md` |
| Custom agents | `~/.copilot/agents/<name>.agent.md` |
| Skills | `~/.copilot/skills/<id>` (a junction or symlink to the skill's home when Codex or Claude Code also gets it) |
| Settings (model, effort, per-agent models) | through `copilot config` (agtk left settings alone) |
| Git guard | a rule in the instructions only, no hook |

Keep the file name `agtk.instructions.md`: machines set up earlier have it, and a second
instructions file would load the same rules twice.

## Instructions: `~/.copilot/instructions/agtk.instructions.md`

Build it in this order:

1. Frontmatter that applies it to every file, exactly:
   ```
   ---
   applyTo: "**"
   ---
   ```
2. The core text (`common.md`, "Building the instruction text"): `base/AGENTS.md`,
   `profiles/<profile>/AGENTS.md`, the shell rule. In the profile text, replace the
   "Model choice" section with the role table from `routing/copilot.md` (Role, Model and
   Effort columns).
3. When the profile has `git-guard`: a newline, then the git-guard text from
   `common.md` (`## Git guard` ...).

No routing table with markers: agtk gave Copilot none, since the agents carry their
models. Write the file with the Markdown merge rules: the frontmatter stays first, the
marker block follows it.

Budget: the work profile allows 5000 tokens for this file (`common.md`, "Context budget").

## Custom agents: `~/.copilot/agents/<name>.agent.md`

One file per file in `packs/core/agents/` (`scout`, `implement`, `review`, `mechanic`;
catalog item `subagents`). Translate each (agtk's `copilotAgent`):

1. Remove a leading BOM; turn CRLF into LF.
2. Frontmatter (between the first two `---` lines), line by line:
   - Keep the `name:` and `description:` lines as they are.
   - `tools:` becomes Copilot aliases, in this order, each once, dropping tools with no
     alias (so a read-only agent stays read-only):

     | Alias | Claude Code tools |
     |---|---|
     | `read` | Read |
     | `search` | Grep, Glob |
     | `edit` | Edit, Write, MultiEdit, NotebookEdit |
     | `execute` | Bash, PowerShell |
     | `web` | WebFetch, WebSearch |

     Written as `tools: [read, search]`. No `tools:` line in the source: write none
     (all tools).
   - Drop every other key: `model` (Claude aliases such as `sonnet` mean nothing here),
     `effort`, `color`, anything else.
   - agtk added `model: <id>` last when routing named a confirmed Copilot model for the
     agent. Today the model comes from `copilot config` instead (below); write `model:`
     into the file only if that fails.
3. Keep the body after the frontmatter unchanged.
4. A file without that frontmatter is copied as it is (after step 1).

Example: `review.md` with `tools: Read, Grep, Glob, Bash`, `model: opus`,
`effort: medium`, `color: purple` becomes `name`, `description`,
`tools: [read, search, execute]`.

## Settings, models and effort

agtk did not touch Copilot's settings (in its time there was no documented default-model
key, and unknown keys warn at startup). Set them as the "Settings" part of `routing/copilot.md` says:
`copilot config` for most keys, `/model --global` for the default model and `settings.json` for subagents. In a company setup, change models only where
"Company policy" in `common.md` allows:

```bash
copilot config model <model id>
copilot config effortLevel <effort>
copilot config subagents.agents.<agent>.model <model id>
copilot config subagents.agents.<agent>.effortLevel <effort>
copilot config footer.showModelEffort true
copilot config footer.showAiUsed true
```

- Check first with `/model` that the plan offers each model and effort (left and right
  arrows step through a model's efforts); take the nearest and tell me.
- If `copilot config` refuses a `subagents.agents...` key, set the same values in
  `/subagents`; if that does not list the custom agents, put `model:` into each agent file
  and tell me the effort could not be set.
- `copilot config --list` shows the result.

## Skills

Follow `common.md`, "Skills". Copilot gets a skill when its catalog `tools` lists
`copilot`. User level only: agtk installed no project skills for Copilot, since where it
reads a repository's skills was not confirmed.

- Codex also gets the skill: its home is `~/.agents/skills/<id>`; link
  `~/.copilot/skills/<id>` to it.
- Else Claude Code gets it: link to `~/.claude/skills/<id>`.
- Else the skill lives in `~/.copilot/skills/<id>` itself, with its pin file.

Junctions need no admin rights on Windows (`common.md`). Whether Copilot honours
`disable-model-invocation: true` for explicit-only skills is not known; agtk used the same
`SKILL.md` for every harness.

## Git guard

Only the instruction text guards Copilot. agtk wrote no Copilot hook because what Copilot
CLI passes to a `preToolUse` hook was not documented, and neither the Go code nor the docs
name Copilot deny rules or permission settings for it. Do not add a hook or permission
rules for Copilot on your own; if you find a documented way, tell me.

The text (also in `common.md`):

```
## Git guard
Never run `git push`, `git reset --hard` or `git clean` (a dry run such as `git clean -n` is fine). When one of them is needed, say so and let me run it.
```

`base/AGENTS.md` adds the rule for recursive deletes.

## Not for Copilot

MCP servers (no catalog MCP item lists `copilot`), plugins, Codex execpolicy rules, stop
checks (Claude Code and Codex only), project skills.

## Catalog fields for Copilot

| Kind | What it becomes here |
|---|---|
| `instructions` | part of `agtk.instructions.md` |
| `hook` `git-guard` | the git-guard text in the instructions |
| `agents` | `~/.copilot/agents/<name>.agent.md`, translated |
| `skill` | `~/.copilot/skills/<id>` (user scope only) |
| `mcp`, `plugin`, `rules`, `hook` `stop-checks` | not for Copilot |

`explicit_only` sets the same `SKILL.md` and `openai.yaml` changes as elsewhere. `os` as
in `common.md`; items with `scope: project` are skipped for Copilot.

## Check

Start Copilot CLI and ask which instructions and agents it loaded and which model and
effort each agent uses. `copilot config --list` shows the settings.

# Claude Code

Read `harness/common.md` first: backups, merge rules, skills and the git guard are
described there once.

## Detect

- `claude --version` prints a version: installed.
- Hooks allowed (tier A) unless `node` is missing or a managed settings file blocks user
  hooks (`common.md`, "Hooks allowed?").

## Where things go

`~` is `%USERPROFILE%` on Windows, `$HOME` on Linux and macOS.

| Piece | Path |
|---|---|
| Instructions | `~/.claude/CLAUDE.md` |
| Settings (model, efforts, hooks, deny rules) | `~/.claude/settings.json` |
| Subagents | `~/.claude/agents/<name>.md` |
| Skills | `~/.claude/skills/<id>` (a junction or symlink to `~/.agents/skills/<id>` when Codex also gets the skill) |
| MCP servers | user scope, through `claude mcp add` (agtk never edited Claude Code's own MCP file) |
| Plugins | through `claude plugin ...` |
| Git guard script | `~/.config/agent-config/hooks/git-guard.mjs` |
| Project: stop checks | `<project>/.claude/settings.local.json` |
| Project: skills | `<project>/.claude/skills/<id>` |

Managed settings (read only, never change): `%ProgramFiles%\ClaudeCode\managed-settings.json`,
`%ProgramData%\ClaudeCode\managed-settings.json`; `/etc/claude-code/managed-settings.json`
on Linux and macOS.

## Instructions: `~/.claude/CLAUDE.md`

1. Build the core text (`common.md`, "Building the instruction text").
2. Routing text: in the profile text, replace the "Model choice" section's body with the
   "## Roles" table of `routing/claude-code.md`, then a blank line, then its
   "## Fallbacks" table, each followed by the lines of its section that start with `> `
   (without the `> `); keep the `## Model choice` heading. This is the only routing
   text: add no separate "Model routing" marker block (agtk's, in `common.md`, is
   history).
3. Write it with the Markdown merge rules. CLAUDE.md stands alone: it does not
   `@import` AGENTS.md. agtk replaced an older one-line `@import` CLAUDE.md (after a
   backup); treat such a file as ours.

## Settings: `~/.claude/settings.json`

Merge key by key (`common.md`, JSON). What agtk set:

- `model`: the default model id, only when routing is on (for example
  `claude-sonnet-5-5`).
- `modelSettings.<model id>.effortLevel`: one entry per model (agtk's presets:
  `claude-opus-5-5` medium, `claude-sonnet-5-5` high, `claude-haiku-5-5` medium). Set
  only `effortLevel`; keep the other keys of that entry and the entries of other models.
- The profile's `claude_model_settings` file (`profiles/home/claude/model-settings.json`):
  for each model id in it, replace that model's whole entry under `modelSettings`. It wins
  over the routing values; tell me where the two differ. Not in a company setup.
- Git guard (below): a hook group, or deny rules in tier B.

Leave every other key as it is (permissions you approved, plugins, env, status line).

## Subagents: `~/.claude/agents/`

Copy each file of `packs/core/agents/` (catalog item `subagents`: `scout`, `implement`,
`review`, `mechanic`) to `~/.claude/agents/<same name>`. Keep the file as it is, except
the `model:` and `effort:` lines of the frontmatter:

- Routing names a model for the agent: set `model: <id>` and `effort: <level>` from
  `routing/claude-code.md`.
- Company setup, or routing with confirmed models but none for this agent: set
  `model: inherit` and remove the `effort:` line.
- Otherwise keep the file's own values (`model: haiku`, `effort: medium`, ...).

Frontmatter edit rule (agtk's `SetFrontmatter`): change only those two lines; keep other
keys, line endings, a BOM and the body. A missing key goes on a new line just before the
closing `---`. Setting a key to nothing removes its line. A file without frontmatter is
copied unchanged.

agtk overwrote these four files on each run (after a backup) and never deleted agents it
did not install.

## Skills

Follow `common.md`, "Skills". Claude Code gets a skill when its catalog `tools` lists
`claude_code`. Its folder is `~/.claude/skills/<id>`: the skill itself when Codex does
not get it, else a link to `~/.agents/skills/<id>`. `disable-model-invocation: true` in
`SKILL.md` is how Claude Code hides an explicit-only skill. Project skills go into
`<project>/.claude/skills/` (linked from `<project>/.agents/skills/` when Codex gets them).

## Git guard

Copy `enforcement/hooks/git-guard.mjs` to `~/.config/agent-config/hooks/`.

Tier A: in `~/.claude/settings.json`, set this group under `hooks.PreToolUse` with the
hook-group rule of `common.md` (it replaces agtk's group, which ran
`~/.agtk/bin/agtk.exe` with args `["hook", "git-guard"]`, and `v0.2.0:install.ps1`'s older one):

```json
{
  "matcher": "Bash|PowerShell|mcp__.*__ctx_(execute|batch)",
  "hooks": [
    {
      "type": "command",
      "command": "node",
      "args": ["<absolute path>/.config/agent-config/hooks/git-guard.mjs"],
      "timeout": 10,
      "onFailure": "block"
    }
  ]
}
```

- Use the absolute path with forward slashes; `~` is not expanded here.
- `"onFailure": "block"` makes it fail closed: if `node` cannot start or the hook times
  out after 10 s, the command is blocked. agtk and `v0.2.0:install.ps1` both set it.
- The matcher also covers context-mode's sandbox tools; the script checks their
  `code`/`commands` input.

Tier B (no hooks): append these to `permissions.deny` if missing, keeping existing
entries. They match by prefix only, so they are weaker than the hook (no `git -C dir push`,
no `git clean`, no deletes):

```
Bash(git push:*)
Bash(git reset --hard:*)
PowerShell(git push:*)
PowerShell(git reset --hard:*)
```

Check: in a scratch git repo, ask Claude Code to run `git push --dry-run origin main`;
the answer must mention `git-guard` (`common.md`, "Check the result").

## Stop checks (per project)

Only when I ask for checks in a project (catalog `stop-checks`). In
`<project>/.claude/settings.local.json` set this group under `hooks.Stop` (hook-group
rule; it is ours when it mentions `stop-checks`), then git-exclude
`.claude/settings.local.json`:

```json
{
  "hooks": [
    {
      "type": "command",
      "command": "node",
      "args": ["<absolute path>/.config/agent-config/hooks/stop-checks.mjs", "<check command>", "300"],
      "timeout": 330
    }
  ]
}
```

## MCP servers

For each chosen `kind: mcp` item whose `tools` lists `claude_code` (today `context7`;
blocked in a company setup unless allowed):

1. `claude mcp get <id>` succeeds: it is there, do nothing.
2. Else `claude mcp add --scope user --transport http <id> <mcp.url>`.

If `claude` cannot run here, skip it and tell me. MCP tools load only when used, so they
cost no context up front.

## Plugins

For each chosen `kind: plugin` item (`context-mode`, `pyright-lsp`; never in a company
setup unless allowed), in this order:

1. Each `npm` package `name@version`: if `npm ls -g --depth=0 <name>` does not show
   `name@version`, run `npm install -g <name@version> --no-fund --no-audit`.
2. If `claude plugin marketplace list` does not show the part of `plugin.id` after `@`,
   run `claude plugin marketplace add <plugin.marketplace>`.
3. If `claude plugin list` does not show `plugin.id`, run
   `claude plugin install <plugin.id>`.

Record these commands as not undoable. Skip with a note when `claude` or `npm` is missing.

## Catalog fields for Claude Code

| Kind | What it becomes here |
|---|---|
| `instructions` | part of CLAUDE.md |
| `hook` `git-guard` | PreToolUse hook (tier A) or `permissions.deny` (tier B) |
| `hook` `stop-checks` | project Stop hook, on request |
| `agents` | files in `~/.claude/agents/` |
| `skill` | `~/.claude/skills/<id>` |
| `mcp` | `claude mcp add --scope user` |
| `plugin` | `claude plugin install`, after its `npm` packages |
| `rules` | not for Claude Code (Codex only) |

`explicit_only` means `disable-model-invocation: true`. `os` and `scope` as in
`common.md`.

## Cloud sessions

The `cloud` profile (claude.ai/code containers, Linux) installs Claude Code only:
instructions, subagents and skills, no hooks (pushes must work there), no MCP, no
plugins or npm. See `docs/cloud-sessions.md`.

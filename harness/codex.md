# Codex

Read `harness/common.md` first: backups, merge rules, skills and the git guard are
described there once.

## Detect

- `codex --version` prints a version: installed.
- Hooks allowed (tier A) unless `node` is missing or Claude Code's managed settings
  block user hooks (`common.md`, "Hooks allowed?"). agtk used the same tier for Codex.
- Report, do not change, a Codex requirements file: `%ProgramData%\OpenAI\Codex\requirements.toml`
  on Windows, `/etc/codex/requirements.toml` elsewhere.

## Where things go

`~` is `%USERPROFILE%` on Windows, `$HOME` on Linux and macOS.

| Piece | Path |
|---|---|
| Instructions | `~/.codex/AGENTS.md` |
| Settings (default model, effort, MCP servers) | `~/.codex/config.toml` |
| Extra profiles | `~/.codex/<name>.config.toml` (agtk's layout, see below) |
| Execpolicy rules | `~/.codex/rules/agent-config.rules` |
| Hooks | `~/.codex/hooks.json` |
| Skills | `~/.agents/skills/<id>` (Codex reads this folder; the shared home for skills) |
| Git guard script | `~/.config/agent-config/hooks/git-guard.mjs` |
| Project: stop checks | `<project>/.codex/hooks.json` |
| Project: skills | `<project>/.agents/skills/<id>` |

A Claude-only setup creates nothing under `~/.codex`.

## Instructions: `~/.codex/AGENTS.md`

1. Build the core text (`common.md`, "Building the instruction text").
2. Routing text: in the profile text, replace the "Model choice" section's body with the
   "## Roles" table of `routing/codex.md`; keep the `## Model choice` heading. Add no
   separate routing marker block. (agtk, historical, do not write: agtk added such a
   block only when I had confirmed models, `answers.models`; plan-only routing gave
   Codex none.)
3. Write it with the Markdown merge rules.

## Settings: `~/.codex/config.toml`

Edit with the TOML rules of `common.md` (BOM stripped, line endings kept, only the
top-level part before the first `[table]`).

- Default model and effort, top-level keys `model` and `model_reasoning_effort`:
  - From the profile's `codex_defaults` file (`profiles/home/codex/default.toml`): read
    only those two keys from its top-level part, in the order they appear, values as
    written (`"gpt-6.1-sol"` with quotes). Not in a company setup.
  - Else, when routing gives Codex a default: `model = "<id>"` and
    `model_reasoning_effort = "<effort>"`; with no effort, delete that line.
  - Else leave both keys alone.
  The rest of the file belongs to the Codex app; do not touch it.
- MCP servers: for each chosen `kind: mcp` item whose `tools` lists `codex` (today
  `context7`), unless a line starting with `[mcp_servers.<id>]` exists, append:

  ```toml
  [mcp_servers.context7]
  url = "https://mcp.context7.com/mcp"
  enabled_tools = ["resolve-library-id", "query-docs"]
  ```

  `url` is `mcp.url`, `enabled_tools` is `mcp.codex_enabled_tools`, each quoted. An
  existing table is left as it is. Blocked in a company setup unless allowed.

## Extra profiles

The profile's `codex_profiles` files (`profiles/home/codex/deep.config.toml`,
`quick.config.toml`) were copied by agtk and `v0.2.0:install.ps1` unchanged into `~/.codex/`
under the same file names; their comments name `codex --profile deep` and
`codex --profile quick`. Not in a company setup. Whether this Codex version reads
profiles from such files or only from `[profiles.<name>]` tables in `config.toml` was not
checked in the Go code; check `codex --help` and tell me if they are not picked up.

## Execpolicy rules

Catalog item `codex-rules`: copy `enforcement/codex-rules/agent-config.rules` to
`~/.codex/rules/agent-config.rules` (replace it if it differs; it is ours). It forbids the
command prefixes `git push` and `git reset --hard`. It needs no hook trust and works in
tier A and B, but matches literal prefixes only (`git -C dir push` passes). The hook is the
main layer.

## Git guard (hook)

Tier A only, and only when the profile has `git-guard`. agtk installed it for Codex even
when Claude Code was not configured.

Copy `enforcement/hooks/git-guard.mjs` to `~/.config/agent-config/hooks/`. In
`~/.codex/hooks.json` set this group under `hooks.PreToolUse` with the hook-group rule of
`common.md` (it replaces agtk's group, whose command was `"<home>/.agtk/bin/agtk.exe" hook
git-guard`):

```json
{
  "matcher": "^Bash$",
  "hooks": [
    {
      "type": "command",
      "command": "node \"C:/Users/<me>/.config/agent-config/hooks/git-guard.mjs\"",
      "timeout": 10,
      "statusMessage": "git-guard"
    }
  ]
}
```

- `command` is one string: `node`, a space, the absolute script path with forward
  slashes in double quotes.
- Codex skips untrusted hooks silently. After adding or changing the hook, tell me to
  open Codex and run `/hooks` to trust it. agtk asked only when the command was new.
- agtk set no failure mode for Codex hooks, so unlike Claude Code it is not known to fail
  closed when `node` cannot start; the execpolicy rules are the backstop.

Tier B: no hook. The execpolicy rules above are all Codex gets.

## Skills

Follow `common.md`, "Skills". Codex gets a skill when its catalog `tools` lists `codex`;
then `~/.agents/skills/<id>` is the skill's home and Claude Code and Copilot link to it.
An explicit-only skill is hidden from Codex by `agents/openai.yaml`:

```yaml
policy:
  allow_implicit_invocation: false
```

Project skills go into `<project>/.agents/skills/<id>`; git-exclude `.agents/skills/`.

## Stop checks (per project)

Only when I ask for checks in a project. In `<project>/.codex/hooks.json` set this group
under `hooks.Stop` (hook-group rule; ours when it mentions `stop-checks`), git-exclude
`.codex/hooks.json`, and tell me to trust it with `/hooks`:

```json
{
  "hooks": [
    {
      "type": "command",
      "command": "node \"<absolute path>/.config/agent-config/hooks/stop-checks.mjs\" \"<check command>\" 300",
      "timeout": 330
    }
  ]
}
```

Escape each `"` inside the check command as `\"` in that string (then as JSON).

## Catalog fields for Codex

| Kind | What it becomes here |
|---|---|
| `instructions` | part of `~/.codex/AGENTS.md` |
| `hook` `git-guard` | PreToolUse hook in `hooks.json` (tier A) |
| `hook` `stop-checks` | project Stop hook, on request |
| `rules` | `~/.codex/rules/<file name>` |
| `skill` | `~/.agents/skills/<id>` |
| `mcp` | `[mcp_servers.<id>]` in `config.toml` with `enabled_tools` |
| `agents`, `plugin` | not for Codex |

`explicit_only` means the `openai.yaml` policy above. `os` and `scope` as in `common.md`.

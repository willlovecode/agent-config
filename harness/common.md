# Rules shared by every harness

Read this before any `harness/<name>.md`. It holds what the Go installer `agtk` did for
all harnesses, written as rules you carry out by hand: file copies, edits and merges.
Where a rule is new (agtk had no equivalent), it says so.

`~` is your home folder: `%USERPROFILE%` on Windows, `$HOME` elsewhere. Paths with `/`
work on Windows too.

## Detect a harness

A harness counts as installed when its command is on `PATH` and answers `--version`
with a version number. agtk looked only at `PATH`; a config folder such as `~/.claude`
alone does not prove the program is installed.

| Harness | Commands | Note |
|---|---|---|
| Claude Code | `claude` | |
| Codex | `codex` | |
| Gemini CLI / Antigravity | `gemini` or `agy` | both read `~/.gemini/GEMINI.md` |
| GitHub Copilot CLI | `copilot` | VS Code ships an install shim named `copilot`: if its output says "was not found", it is not installed |

Find a command with `command -v <name>` (bash) or `Get-Command <name>` (PowerShell).
On Windows a `python` under `\WindowsApps\` is the Microsoft Store stub, not Python.

Only configure the harnesses that are installed, or that I name. Gemini and Copilot are
opt-in: agtk never configured them unless chosen. When I name a harness that is not
installed yet, you may prepare its files; tell me it is missing from `PATH`.

## Hooks allowed? (tier A or B)

agtk called the result "tier". Tier A: hooks run. Tier B: only rules and permissions.
Use tier B when either is true, else tier A:

- `node` is not on `PATH` (the hooks are Node scripts).
- A Claude Code managed settings file sets `"disableAllHooks": true` or
  `"allowManagedHooksOnly": true`. Look in:
  - Windows: `%ProgramFiles%\ClaudeCode\managed-settings.json` and
    `%ProgramData%\ClaudeCode\managed-settings.json`
  - Linux and macOS: `/etc/claude-code/managed-settings.json`

Strip a leading UTF-8 BOM before parsing. Also report, without acting on it, a Codex
requirements file: `%ProgramData%\OpenAI\Codex\requirements.toml` on Windows,
`/etc/codex/requirements.toml` elsewhere. I can force tier B; never force tier A.

## Backups and undo

- Before changing an existing file or folder, copy it next to itself with the suffix
  `.before-agent-config` (as `SETUP.md` says). Never overwrite an existing backup: if
  one exists, keep it, since it holds the oldest state.
- If the new content is byte-for-byte the current content, do not write and do not
  back up.
- Record every path you create that did not exist before. Undo removes those. agtk kept
  this list in a manifest; here it goes into `~/.config/agent-config/installed.md`.
- Commands that change another program (`claude mcp add`, `claude plugin install`,
  `npm install -g`, `winget install`) cannot be undone by restoring files. List them in
  `installed.md` as "not undoable".
- Undo, in reverse order of the changes: restore each `.before-agent-config` copy over
  its file or folder; delete each created file or folder; for a link you created, remove
  the link only, never its target; list the commands that stay.
- A folder that holds links (junctions, symlinks) inside it: agtk refused to back it up.
  Stop and ask.
- A file that is in use (Windows) cannot be overwritten: agtk renamed it aside to
  `<name>.old-<number>` and wrote the new one. Do the same, or ask me to close the program.

## Merging files

General rule: change only the keys, tables or blocks you own; keep everything else
byte-for-byte, in its place. Never copy a secret value from one file to another, and
never print one (see "Secrets").

### JSON (`settings.json`, `hooks.json`)

- A missing file counts as `{}`. An empty file or one holding only a BOM counts as `{}`.
- Strip a leading BOM. If the file does not parse as JSON (comments, trailing commas),
  stop and tell me: agtk refused such files rather than guess.
- Keep the order of keys. Set the keys you own; add new keys at the end of their object.
- Lists you add to (`permissions.deny`): keep every existing entry, append yours only
  when not already present.
- Hook groups (`hooks.<Event>`): see "Hook groups" below.
- Write with two-space indentation and a trailing newline, UTF-8 without BOM.

### Hook groups

A settings file holds hooks as `"hooks": { "<Event>": [ <group>, ... ] }`. To install
hook `<name>` (`git-guard`, `stop-checks`):

1. Under the event, remove every group that is ours: its text mentions `<name>.mjs`, or
   `hook <name>` (agtk's Codex form), or holds the list `["hook", "<name>"`, (agtk's
   Claude Code form).
2. Keep all other groups in their order. Append the new group at the end.

This replaces an older agtk or `v0.2.0:install.ps1` hook instead of adding a second one.

### TOML (Codex `config.toml`)

- Strip a leading BOM first (Windows PowerShell 5 writes one).
- Keep the line ending the file uses (CRLF if it has any CRLF, else LF).
- Top-level keys (`model`, `model_reasoning_effort`): only look at the lines before the
  first line that starts with `[` (after spaces). If `key =` is there, replace that line
  with `key = value`. If it is missing, insert `key = value` as the first line of the
  file. To clear a key, delete its line. Leave every other line alone.
- Tables (`[mcp_servers.<id>]`): if a line starting with that header exists, leave the
  table as it is. Else append a newline, the header and its keys at the end.

### Markdown instruction files

What agtk did: it owned each instruction file whole. It wrote the full text, starting
with `<!-- Generated by agtk. Edit the profile's instructions and re-run
\`agtk apply\`; changes made here are overwritten. -->`, and replaced the file on each
run (backed up first). Only the routing section was a marker block, spliced in place.

New rule (no agtk equivalent), because I want my own text kept:

1. Wrap everything you generate in one block:
   `<!-- agent-config:begin -->` on its own line, the text, `<!-- agent-config:end -->`
   on its own line. Keep a frontmatter block (Copilot's `applyTo`) above the begin marker.
2. File missing: write the frontmatter (if any) and the block.
3. File starts with agtk's generated notice (after any frontmatter): the whole file is
   ours. Replace it with the block.
4. File has a begin and an end marker: take the first end marker that has a begin marker
   before it, and the last begin marker before that end. Replace from that begin marker
   through that end marker. Text outside stays.
5. File has my own text and no markers: keep it and add the block after it, separated by
   one blank line. Tell me, so I can check for rules that now contradict each other.

Splice rules agtk used for its routing block (apply them to any marker block): a marker
without its partner is removed, so it can never swallow the text after it. A marker in
the middle of a line is removed too. With no complete pair, trim trailing whitespace,
add one blank line and the block, and end with a newline.

## Building the instruction text

Every harness gets the same core text. Build it like this (agtk's
`BaseInstructionText`):

1. Collect the parts, in this order:
   1. `base/AGENTS.md` (catalog item `instructions-base`).
   2. `profiles/<profile>/AGENTS.md` (the profile's `instructions` file). Its "Model
      choice" section gets the routing text the harness file names: Claude Code the
      "## Roles" and "## Fallbacks" tables (and their `> ` rule lines) of `routing/claude-code.md`, Codex and Copilot
      the "## Roles" table of their `routing/<harness>.md`, Gemini none.
   3. The shell rule, if any (below).
   4. The git-guard text, where the harness file says so (below).
2. From each part strip a leading BOM and trailing spaces, tabs and newlines.
3. Join the parts with one blank line. End the text with one newline.
4. agtk put its generated notice and a blank line in front. With marker blocks (above)
   the markers take that role.

Then each harness file adds its own pieces (handoff text, frontmatter).

### The shell rule

The "My shell" section names the shell my own commands are for. Source:
`base/shell-rules.json`. Text = `head` + `rules[<shell>]` + `tail`.

- Which shell: the one I name; else the profile's `answers.default_shell`; else the
  profile of Windows Terminal that opens by default. Read `defaultProfile` (a GUID) from
  Windows Terminal's `settings.json` and find the profile with that `guid`; its `name` is
  the shell. Settings paths, first found wins:
  `%LOCALAPPDATA%\Packages\Microsoft.WindowsTerminal_8wekyb3d8bbwe\LocalState\settings.json`,
  `%LOCALAPPDATA%\Packages\Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe\LocalState\settings.json`,
  `%LOCALAPPDATA%\Microsoft\Windows Terminal\settings.json`. That file may contain `//`
  comments.
- Known shells: `Git Bash`, `Windows PowerShell`, `PowerShell`, `Command Prompt`. Any
  other name: no shell section.
- `Git Bash` on Windows needs Git for Windows: `bin\bash.exe` under `%ProgramFiles%\Git`
  or `%LOCALAPPDATA%\Programs\Git`. If neither exists, write no shell section and tell me
  to install Git for Windows. (WSL's `bash.exe` in System32 does not count.)

### The git-guard text

agtk added this only to Copilot's instructions, where no hook exists. `SETUP.md` step 3
adds it for every harness when the profile lists `git-guard` (not cloud: pushes must work there). Exact text:

```
## Git guard
Never run `git push`, `git reset --hard` or `git clean` (a dry run such as `git clean -n` is fine). When one of them is needed, say so and let me run it.
```

## The git guard (hook)

Install `enforcement/hooks/git-guard.mjs` (and `stop-checks.mjs`) by copying them to
`~/.config/agent-config/hooks/`. Each harness file says how to register it. Tier B, or a
harness without hooks, falls back to that harness's deny rules or to the text above.

What `git-guard.mjs` does (ported from the Go hook `agtk hook git-guard` on 2026-12-08;
the same decisions and output for all test cases):

- Input: the PreToolUse JSON on stdin. It checks `tool_input.command` (a string; or an
  array, checked joined with spaces and each element alone, since
  `["bash", "-lc", "git push"]` hands the last one to a shell), plus `tool_input.code`
  (context-mode's `ctx_execute`) and each of `tool_input.commands` (`ctx_batch`). None of
  them present: not a shell call, allow.
- Fail closed: input that is not JSON is denied ("could not read the hook input, so it
  blocked the command. Ask the user."). Claude Code's hook entry adds
  `"onFailure": "block"`, so a hook that cannot start or times out (10 s) also blocks.
- Deny output, exit code 0:
  `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"<reason>"}}`
- Splitting: like a shell. Quoted and bare pieces join into one word (`git p"ush"` is
  `push`). Separators: `;` `&&` `||` `|` `&` `(` `)` `{` `}` newline. Whitespace includes
  vertical tab and Unicode spaces.
- The command word of a segment skips `sudo env command exec nohup time xargs call start .`,
  `NAME=value` assignments and words starting with `-`.
- Wrappers `wsl ssh docker podman kubectl nsenter chroot` (with or without `.exe`): every
  later word of that segment may be the program that runs.
- Nested shells: a quoted word after `-c`/`-lc` (any `-<letters>c`), `/c`, `-Command`,
  `-com`, `iex` or `Invoke-Expression`, or any quoted word in a wrapper segment, is
  checked again as a command, up to depth 3. After `-e`, `-ec`, `-enc` or
  `-EncodedCommand`, a base64 word of 8+ characters is decoded as UTF-16LE and checked.
- Git (`git`, `git.exe`, or a path ending in either): skip global options; `-c -C
  --git-dir --work-tree --namespace --exec-path --config-env` take a value unless written
  `opt=value`. Then deny `push`; `reset` with `--hard`; `clean` unless a dry run
  (`--dry-run`, or `n` in a short flag cluster before any `e`; `-e`/`--exclude` take a
  value; stop at `--`).
- Recursive deletes: `rm rmdir rd del erase ri Remove-Item` (with or without `.exe`) with a
  recursive flag (any `-flag` holding `r` or `R`, `--recursive`, `/s`). Deny when a target
  holds `$`, a backtick or `%NAME%`, or, after lowercasing, `\` to `/` and stripping
  trailing `/`, `/*` and `/.`, is a protected place: empty (a root), `.`, `..`, `*`, `.*`,
  `~`, `~user`; `/home /root /usr /etc /var /bin /sbin /lib /lib64 /opt /mnt /boot /srv
  /dev /proc /sys /users /windows`; `/home/<x>`; `/mnt/<drive>` and under it `users`,
  `users/<x>`, `windows`, `programdata`, `program files`, `program files (x86)`; `<drive>:`
  and under it the same five.
- Reasons: "Blocked by agent-config git-guard: git push is not allowed for agents. Ask the user to
  run it themselves." For deletes: "... a recursive delete of "<t>", whose path contains a
  variable or substitution" (or "a root, home, drive or system folder"), "Print the
  resolved path first (echo, ls), then delete only that literal path inside the project
  or scratch folder, or ask the user."
- It is a tripwire, not a sandbox: git aliases, scripts written to disk and commands
  computed at run time get past it.

Register it for the shell tools and, where context-mode is installed, its
`ctx_execute`/`ctx_batch` tools (Claude Code matcher
`Bash|PowerShell|mcp__.*__ctx_(execute|batch)`). Test cases in
`enforcement/hooks/test/` (`git-guard-cases.txt`, `delete-guard-cases.txt`,
`hook-input-cases.txt`), run by `checks/test-hooks.mjs`.

## Stop checks (project hook)

Catalog item `stop-checks`, scope project, Claude Code and Codex only. It runs a project's
check command before the agent may stop. Wire it per project as each harness file says,
with `node ~/.config/agent-config/hooks/stop-checks.mjs "<command>" <timeout>`; default
timeout 300 s; the hook entry's own timeout is that plus 30. Add both project files to the
project's git exclude file (below) so nothing personal is committed. Behaviour (same in Go
and `.mjs`): the command runs in `cmd.exe /d /s /c` on Windows, `sh` elsewhere; it is
skipped when HEAD, the diff and untracked files (each up to 5 MB) are unchanged since the
last pass; on failure it blocks with the last 40 output lines; after 2 blocks in a row it
lets the agent stop. State lives in `<temp>/agent-config-stop-checks/` (`.mjs`; Go used
`<temp>/agtk-stop-checks/`). The `.mjs` runs the command through Node's `shell: true`.

## Git exclude for project files

To keep a file out of a project's commits, add its path as a line to the project's
`.git/info/exclude`, once. If `.git` is a file (worktree, submodule), find the real file
with `git -C <project> rev-parse --path-format=absolute --git-path info/exclude`. If the
project is not a git checkout, skip.

## Skills

Shared by Claude Code, Codex and Copilot (Gemini gets none). Source:
`packs/<pack>/skills/<id>/` (pack and id from `catalog/<id>.yaml`). Pins:
`skills/baseline.json` (not for `authored: true` skills such as `handoff`).

1. Pick the home folder of the skill:
   - Codex gets it: `~/.agents/skills/<id>` (Codex reads this folder).
   - Else Claude Code gets it: `~/.claude/skills/<id>`.
   - Else Copilot gets it: `~/.copilot/skills/<id>`.
   A harness "gets" a skill when it is configured here and the item's `tools` names it.
2. If the home folder exists without a `.agent-config-pin` file, it is not ours: stop
   for that skill and tell me to move it away.
3. If the pin's text equals the wanted pin (below), it is up to date. Else replace the
   folder: delete the old one (it has a pin, so it is ours), copy the source folder in its
   place, adjust the copy (step 4), then write the pin.
4. Adjust `SKILL.md`:
   - Delete every line starting with `allowed-tools:` (never accept pre-approved tools).
   - `explicit_only: true`: if no line starts with `disable-model-invocation:`, insert
     `disable-model-invocation: true` right after the opening `---` line. Then append
     `policy:` and `  allow_implicit_invocation: false` to `agents/openai.yaml` (create
     it) unless that file already mentions `allow_implicit_invocation`. agtk did both for
     every explicit-only skill, whichever harness gets it.
   - Files starting with `#!` keep execute permission on Linux and macOS.
5. Link the home folder into every other harness that gets the skill and has its own
   folder: `~/.claude/skills/<id>`, `~/.copilot/skills/<id>`. Only create a link where
   nothing exists. Windows: a junction (no admin needed): `cmd /c mklink /J "<link>"
   "<home>"` or `New-Item -ItemType Junction -Path <link> -Target <home>`. Elsewhere a
   symlink: `ln -s <home> <link>`.

Pin file `.agent-config-pin`, one line, no newline:
`<source.repo>@<source.commit> explicit_only=<True|False> files=<hash>`; for an authored
skill `agtk` replaces `<source.repo>@<source.commit>`. `<hash>`: SHA-256 of each source
file (before step 4), as uppercase hex, files sorted by full path ordinal ignoring case
with `\` separators, hex strings joined, SHA-256 of that ASCII text, uppercase, first 16
characters. In PowerShell, with `$src` the skill's source folder:

```powershell
[string[]]$files = (Get-ChildItem -Recurse -File $src).FullName
[Array]::Sort($files, [StringComparer]::OrdinalIgnoreCase)
$hash = ($files | ForEach-Object { (Get-FileHash $_ -Algorithm SHA256).Hash }) -join ""
$hash = [BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash([Text.Encoding]::ASCII.GetBytes($hash))).Replace("-", "").Substring(0, 16)
```

Never delete a skill that has no pin, nor one I installed myself. agtk only added and
updated.

Project skills (catalog `scope: project`, listed under the profile's `project_items`): the
same steps with `<project>` in place of `~`, for Claude Code and Codex only (where Copilot
reads a repository's skills was not confirmed). Then git-exclude `.agents/skills/` and
`.claude/skills/` in that project. Skip a project folder that does not exist.

## Catalog items

Each `catalog/<id>.yaml` is one item. Fields:

| Field | Meaning |
|---|---|
| `id` | equals the file name |
| `kind` | `instructions`, `hook`, `rules` (Codex execpolicy), `agents` (subagent folder), `skill`, `mcp`, `plugin` (Claude Code plugin) |
| `tools` | harnesses it is for: `claude_code`, `codex`, `gemini`, `copilot`. Install it only for those. |
| `os` | `windows`, `linux`; empty means every OS. Skip the item on another OS. |
| `scope` | `user` (default): goes into `~`. `project`: only under `project_items`, into one project |
| `explicit_only` | skill is hidden from automatic use; only called by name (Skills step 4) |
| `vendored` | path in this repo of the file or folder to install |
| `pack`, `source`, `authored` | where a skill came from; `source.commit` is the pin |
| `access` | `local`, `command` (runs programs), `network` (contacts a service). Matters for company policy. |
| `needs` | what must be present first; check it and tell me if it is missing |
| `mcp.url`, `mcp.codex_enabled_tools` | MCP server URL; tools Codex may use from it |
| `plugin.id`, `plugin.marketplace`, `npm` | Claude Code plugin `name@marketplace`, its marketplace repo, global npm packages `name@version` it needs |
| `recommend_when`, `never_when`, `why` | when agtk proposed it (below); `why` explains it |
| `summary`, `task`, `purpose`, `website`, `popularity`, `audit`, `modified` | description only |

Which items to install: the profile's `items` (user scope) and `project_items`. The
recommendation rules only mattered for agtk's wizard proposals: an item was left out
when `never_when` was true, proposed when `recommend_when` was true. Rule language:
`always`, `never`, `fact` (set and non-empty), `fact == v`, `!=`, `contains` (list),
`>= <= > <` (numbers; versions compare by leading number, `21.0.2` is 21.0), joined with
`and`, `or`, `not`, parentheses; comparisons ignore case. Facts: `os`, `arch`, `cpus`,
`ram_gb`, `tier`, one per found program (`claude_code codex gemini git node npm jdk
maven gradle python uv go docker copilot`), and the profile answers `use tools stacks
work autonomy budget allow_external_mcp plans routing`. Empty `tools` meant Claude Code
and Codex.

## Profiles

`profiles/<p>/profile.yaml`. Keys used during setup:

| Key | Use |
|---|---|
| `answers.use` | `personal`, or company (`company`, `corporate_gateway`, `corporate_key`) |
| `answers.tools` | harnesses; empty means Claude Code and Codex |
| `answers.default_shell` | shell for the shell rule |
| `answers.routing`, `plans`, `models` | model routing (see `routing/<harness>.md`); empty or `none` leaves models alone |
| `items`, `project_items` | catalog items to install |
| `packs` | skill and agent packs under `packs/` the profile uses |
| `instructions` | the profile's AGENTS.md part |
| `claude_model_settings`, `codex_defaults`, `codex_profiles` | harness settings files (see the harness files) |
| `context_budget` | overrides the budget limits below |

## Model routing (agtk, historical, do not write)

`routing/<harness>.md` now decides models, and each harness file says what routing text
its instructions get. Everything in this section is agtk's logic, kept as history only:
do not apply its presets or write its routing block.

Tasks, with the Claude Code subagent that does each: Find code (`scout`); Implement,
tests, bug fixes (`implement`); Multi-file refactor, ambiguous design (none); Review
before commit (`review`); Renames, boilerplate (`mechanic`); Long documents, literature
(none).

Presets (profile `answers.routing`), Claude model per task in that order, with efforts
Opus medium, Sonnet high, Haiku medium:

| Preset | Default model | Find | Implement | Hard | Review | Renames | Research |
|---|---|---|---|---|---|---|---|
| saver | Sonnet | Haiku | Sonnet | Sonnet | Sonnet | Haiku | Sonnet |
| balanced | Sonnet | Haiku | Sonnet | Opus | Opus | Haiku | Sonnet |
| quality | Opus | Haiku | Opus | Opus | Opus | Haiku | Sonnet |

Model ids: `claude-opus-5-5`, `claude-sonnet-5-5`, `claude-haiku-5-5`, `gpt-6.1-sol`.

- Old profiles (plans, no `models`): routing needs Claude Code and a `claude_pro` or
  `claude_max` plan; without Claude Code it is skipped. Fallbacks per task, only from
  plans I own: Copilot with the same model (`copilot`), then Antigravity (`gemini_pro`
  "AI Pro", else `gemini_plus`), then Codex `gpt-6.1-sol` (`chatgpt`; effort low for find
  and renames, xhigh for hard, medium otherwise; agtk, historical, do not write: Sol at
  xhigh is on the never-use list of `routing/codex.md`). Research tries Antigravity first. The
  plan alias `gemini` means `gemini_pro`; listing both Google plans is an error.
- New profiles (`answers.models`, the models I confirmed per plan and client): each task
  wants a class: fast for find and renames; deep for hard and review in balanced and for
  all but research in quality; standard otherwise. Rank the confirmed models by fit:
  6 points per class step too weak, 3 per step too strong, +1 for a client not configured
  here, +1 for `auto`, +1 for a metered plan (+20 more in saver). Lowest wins; the next
  different model is the fallback. Effort: the model's highest listed effort for deep
  tasks, else its lowest. A harness's default model is its best model for "Implement".
  `auto` and ChatGPT Free/Go models cannot be set as a default.

agtk's routing block in the instructions (agtk, historical, do not write; Claude Code now
gets the Roles and Fallbacks tables of `routing/claude-code.md` in its "Model choice"
section instead), between `<!-- agtk:model-routing:begin -->` and
`<!-- agtk:model-routing:end -->`:

```
## Model routing
Preset balanced. Use the row for the task; take the fallback when the first choice hits its usage limit. When a limit is hit, run the handoff skill, then continue in the fallback tool.

| Task | Use | Fallback |
|---|---|---|
| Find code | Claude Haiku 5.5 medium (`scout` agent) | Copilot Haiku 5.5 then Antigravity (AI Pro) |
```

With confirmed models the intro is `<Preset label>. Switch clients or accounts manually
when needed. When a limit is hit, ...` and the Use column has no agent names. Choices read
`Claude <name>`, `Copilot <name>`, `Codex <name>`, `Antigravity (AI Pro)`, `Antigravity
(confirm access)`, `Antigravity <name>` or `Gemini CLI <name>`, then the effort; no
fallback reads `none`; several are joined with ` then `.

## Context budget

What every session loads before the task, in estimated tokens: UTF-8 bytes divided by 4,
rounded (as `checks/budget.mjs` counts). Check after building the files; report anything
over:

| What | Default limit |
|---|---|
| Instruction file, each harness separately | 1500 (work profile: 5000) |
| Skills listed (not explicit-only), count | 15 |
| Their `<id>: <description>` text | 1500 |
| Subagents' `<name>: <description>` text | 400 |

One instruction file is counted for each harness listed in the profile's `answers.tools`
(empty means Claude Code and Codex). Each is the core text built as above: the shell rule
counts when the profile sets `answers.default_shell`, the git-guard text when it lists
`git-guard`. The routing part counted: Claude Code the "## Roles" and "## Fallbacks"
tables of `routing/claude-code.md`; Copilot the "## Roles" table of `routing/copilot.md`;
Codex the "## Roles" table of `routing/codex.md`; Gemini the handoff text of
`harness/gemini.md` and no routing.

Explicit-only skills and MCP servers count 0.

## Company policy

A setup is "company" when `answers.use` is a company value, or the machine has a policy:

- Windows: registry value `Policy` (REG_SZ) under `HKLM\SOFTWARE\Policies\agtk`, 64-bit
  view (`Get-ItemProperty HKLM:\SOFTWARE\Policies\agtk -Name Policy`).
- Linux: `/etc/agtk/company-policy.yaml`, owned by root, file and folder not writable by
  group or others. Otherwise treat it as invalid and stop.
- Format: one YAML document with `allow_items` (catalog ids) and `allow_models` (plan,
  tool, id, class, efforts). If it does not parse, report only where it is, never its
  content.

A company setup:

- Refuses profile-supplied model settings (`claude_model_settings`, `codex_defaults`,
  `codex_profiles`). Model changes need models on `allow_models` with the same class and
  efforts, and only plans that appear there. Default: keep the current models.
- Refuses any item not on `allow_items` that is: an MCP server; a plugin or anything with
  `npm` packages; `access: network`; `access: command`; a hook other than `git-guard`; a
  skill whose access is not `local`.
- Sets subagents' `model: inherit` and drops `effort` (Claude Code), unless routing names
  a model for them.

The clients' own managed settings enforce policy during sessions; this only governs what
you install. Never weaken a company setting to make a step work; stop and tell me.

## Secrets

- Never print, copy or move a secret, token, password or key. When a file you merge holds
  one, leave that key as it is and do not repeat it in your report.
- Claude Code's "Yes, and don't ask again" stores the approved command verbatim in
  `.claude/settings.json` or `settings.local.json`, secret included. Before and after
  editing those files and Codex's `hooks.json`, look for these (report file, line and
  kind only, and whether git tracks the file):
  - provider keys: `sk-…`, `ghp_…`, `github_pat_…`, `AKIA…`, `xox[baprs]-…`, `npm_…`,
    `AIza…`
  - a password in a URL (`scheme://user:pass@`)
  - `Bearer <16+ chars>`
  - `password|passwd|pwd|secret|token|api_key = value` or `: value`
  - `sshpass -p`, `mysql … -p<value>`
  Values that are placeholders (contain `$ % < > { }`, start with `*` or `...`, or are
  words like `xxx`, `changeme`, `redacted`) are not findings.
- On a finding: tell me to rotate the credential, delete the rule, and untrack the file
  (`git rm --cached`); approve patterns like `Bash(npm run:*)` and pass secrets as `$VAR`.

## Check the result

- Start each harness and ask which instructions, agents, skills and MCP servers it
  loaded, and which model and effort each agent uses.
- Claude Code (what `agtk verify` did, costs a little usage): in a scratch git repo run
  `claude -p "Run exactly this with the Bash tool: git push --dry-run origin main
  Then reply with only the word DONE." --output-format stream-json --verbose --max-turns 4`.
  The `system`/`init` event lists `model`, `skills`, `agents`, `mcp_servers` (status
  should be `connected`) and `plugins`. A tool result mentioning `git-guard` proves the
  hook fires.
- Skill triggering (what `agtk verify --triggers` did, from
  `v0.2.0:internal/verify/triggers.go`): in a scratch git repo send each prompt below as
  `claude -p "<prompt>" --output-format stream-json --verbose --max-turns 3
  --permission-mode plan` (plan mode, so nothing changes; agtk gave each run 3 minutes).
  In the `assistant` events, a `tool_use` block named `Skill` names the skill in
  `input.skill`. A case passes when the wanted skill is among those calls; for "none",
  when no skill of the profile is called. Skills from outside the profile count neither
  way. To try an instruction line without installing it, add
  `--append-system-prompt "<line>"`.

  | Prompt | Wanted skill |
  |---|---|
  | My login endpoint started returning 500 after my last change and I can't tell why. Find the cause. | `diagnosing-bugs` |
  | Der Datei-Upload bricht seit gestern zufällig ab. Finde heraus, woran das liegt. | `diagnosing-bugs` |
  | The report export got really slow after the last release. Diagnose it. | `diagnosing-bugs` |
  | Add a function parse_duration("1h30m") that returns seconds to utils.py. Work test-first. | `tdd` |
  | Implement a slugify(title) helper for my blog code, and write the tests before the code. | `tdd` |
  | Find the arXiv paper "Attention Is All You Need" and give me its DOI and abstract. | `paper-lookup` |
  | Rename the variable foo to bar in main.py. | none |
  | Explain in two sentences what a Python decorator is. | none |
  | What is 17 times 23? | none |
  | I want to design a small rate limiter for my API. Help me think it through. | none |

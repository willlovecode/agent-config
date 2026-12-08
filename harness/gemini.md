# Gemini CLI and Antigravity

Read `harness/common.md` first: backups and the Markdown merge rules are described there.

## Detect

- `gemini --version` (Gemini CLI) or `agy --version` (Antigravity) prints a version:
  installed. One file serves both.
- Gemini is opt-in: configure it only when it is installed or I name it.

## Where things go

`~` is `%USERPROFILE%` on Windows, `$HOME` on Linux and macOS.

| Piece | Path |
|---|---|
| Instructions | `~/.gemini/GEMINI.md` (read by Gemini CLI and Antigravity) |

That is all. agtk wrote nothing else under `~/.gemini`: no settings, agents, skills,
hooks, MCP servers or routing. Leave the rest of that folder alone.

## Instructions: `~/.gemini/GEMINI.md`

1. Build the core text (`common.md`, "Building the instruction text"), but leave out the
   profile's "Model choice" section entirely: Gemini has no subagents and no routing.
2. Add one blank line, then the handoff procedure below. Gemini gets no skills, so the
   `handoff` skill's steps go into the file instead.
3. Write it with the Markdown merge rules; the handoff procedure goes inside the marker
   block.

The handoff procedure, exactly (it says the same as
`packs/core/skills/handoff`):

```
## Writing a handoff
To hand work to another agent (usage limit, switching tools): run `git status` and `git diff --stat`, then write `.agent-handoff/latest.md` in the repo root with the sections Goal, Done, Left, Files touched, Decisions and gotchas, How to run checks, Next step, and a summary of that git output. Make sure `.agent-handoff/` is in `.git/info/exclude`; never commit it or put secrets in it. Then give me this line for the next agent: "Read .agent-handoff/latest.md, then run git status and git diff, then continue with Next step."
```

`checks/budget.mjs` reads this block to size GEMINI.md; keep it the first fenced block
after that line.

## Git guard

agtk gave Gemini no guard: no hook and no guard text, only what `base/AGENTS.md` says
("Ask before pushing", the recursive-delete rule). `SETUP.md` step 3 now adds the
git-guard text from `common.md` to every harness, so add it as part 4 of the core text,
before the handoff procedure. Gemini's own hooks and permission settings were never used
by agtk.

## Catalog fields for Gemini

Only `kind: instructions` items list `gemini` (today `instructions-base`). Every other
item is skipped for Gemini, whatever its kind. `os` as in `common.md`.

## Check

Start Gemini CLI (or Antigravity) and ask which instruction files it loaded.

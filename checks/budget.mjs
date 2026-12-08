// Measures what every session loads before the task starts, per profile, and fails above
// the budgets in harness/common.md ("Context budget"). Tokens are estimated as bytes/4.
// The instruction text is built as harness/common.md describes: base/AGENTS.md, the
// profile's AGENTS.md with its "Model choice" section replaced by the role table of
// routing/<harness>.md, the shell rule and, when the profile lists git-guard, the git-guard text; GEMINI.md adds the handoff
// procedure from harness/gemini.md. The whole role table is counted, so this errs high.
import { readFileSync, readdirSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const repo = join(dirname(fileURLToPath(import.meta.url)), "..");
const BUDGET = { instructions: 1500, skillCount: 15, skillTokens: 1500, agentTokens: 400 };
const BUDGET_KEYS = { instructions: "instructions", skill_count: "skillCount", skill_tokens: "skillTokens", agent_tokens: "agentTokens" };

const tok = (s) => Math.round(Buffer.byteLength(s) / 4);
const read = (...p) => readFileSync(join(repo, ...p), "utf8");
const clean = (s) => s.replace(/^﻿/, "").replace(/[\r\n \t]+$/, "");

// The lines of a top-level YAML block in profile.yaml, without the block's own line.
function block(profile, name) {
  const out = [];
  let inside = false;
  for (const line of read("profiles", profile, "profile.yaml").split(/\r?\n/)) {
    if (new RegExp(`^${name}:\\s*(#.*)?$`).test(line)) { inside = true; continue; }
    if (inside && /^\S/.test(line)) break;
    if (inside) out.push(line);
  }
  return out;
}

// The profile.yaml `context_budget:` block applied to the default budget.
function limits(profile) {
  const out = { ...BUDGET };
  for (const line of block(profile, "context_budget")) {
    const kv = line.match(/^\s+([\w-]+):\s*(\d+)\s*(#.*)?$/);
    if (kv && BUDGET_KEYS[kv[1]] && Number(kv[2]) > 0) out[BUDGET_KEYS[kv[1]]] = Number(kv[2]);
  }
  return out;
}

// Scalar and [a, b] values under `answers:`.
function answers(profile) {
  const out = {};
  for (const line of block(profile, "answers")) {
    const kv = line.match(/^\s+([\w-]+):\s*(.*?)\s*(\s#.*)?$/);
    if (!kv) continue;
    const v = kv[2];
    out[kv[1]] = v.startsWith("[") ? v.slice(1, -1).split(",").map((x) => x.trim()).filter(Boolean) : v.replace(/^["']|["']$/g, "");
  }
  return out;
}

const listBlock = (profile, name) =>
  block(profile, name).map((l) => l.match(/^\s+-\s+([\w-]+)\s*(#.*)?$/)).filter(Boolean).map((m) => m[1]);

function frontmatter(md) {
  const m = md.match(/^---\r?\n([\s\S]*?)\r?\n---/);
  if (!m) return {};
  const out = {};
  let key = null;
  for (const line of m[1].split(/\r?\n/)) {
    const kv = line.match(/^([\w-]+):\s*(.*)$/);
    if (kv) { key = kv[1]; out[key] = kv[2].replace(/^>-?\s*$/, ""); }
    else if (key && /^\s+/.test(line)) out[key] = `${out[key]} ${line.trim()}`.trim();
  }
  return out;
}

// The first fenced block after the line containing `after` in a Markdown file.
function fenced(file, after) {
  const text = read(...file);
  const i = text.indexOf(after);
  const m = i < 0 ? null : text.slice(i).match(/```[^\n]*\n([\s\S]*?)\n```/);
  if (!m) throw new Error(`${file.join("/")}: no fenced block after "${after}"`);
  return m[1];
}

// The tables under the "## Roles" heading (and "## Fallbacks", where the file has one) of
// routing/<harness>.md: what replaces the profile's "Model choice" section.
function roles(harness) {
  const lines = read("routing", `${harness}.md`).split(/\r?\n/);
  if (!lines.some((l) => /^## Roles\b/.test(l))) throw new Error(`routing/${harness}.md has no "## Roles" section`);
  const rows = [];
  let inside = false;
  for (const l of lines) {
    if (/^## /.test(l)) inside = /^## (Roles|Fallbacks)\b/.test(l);
    else if (/^#/.test(l)) inside = false;
    else if (inside && l.startsWith("|")) {
      // A blank line between two tables, so they do not render as one.
      if (rows.length > 1 && /^\|[-| ]+\|$/.test(l) && rows[rows.length - 1] !== "") rows.splice(rows.length - 1, 0, "");
      rows.push(l);
    } else if (inside && l.startsWith("> ")) {
      // A "> " line is a rule the instructions carry with the tables.
      if (rows.length && rows[rows.length - 1].startsWith("|")) rows.push("");
      rows.push(l.slice(2));
    }
  }
  return `## Model choice\n${rows.join("\n")}`;
}

// The profile text with its "## Model choice" section replaced by `table`.
function withRouting(text, table) {
  return text.replace(/^## Model choice\b[\s\S]*?(?=^## |(?![\s\S]))/m, `${table}\n\n`);
}

function shellRule(ans) {
  const r = JSON.parse(read("base", "shell-rules.json"));
  return r.rules[ans.default_shell] ? r.head + r.rules[ans.default_shell] + r.tail : "";
}

const GUARD = fenced(["harness", "common.md"], "### The git-guard text");
const HANDOFF = fenced(["harness", "gemini.md"], "The handoff procedure, exactly");

function instructions(profile, ans, harness) {
  let own = read("profiles", profile, "AGENTS.md");
  // Gemini (no harness name) gets no "Model choice" section at all (harness/gemini.md).
  own = harness ? withRouting(own, roles(harness)) : withRouting(own, "").replace(/^\s+/, "");
  const guard = listBlock(profile, "items").includes("git-guard") ? GUARD : "";
  return [read("base", "AGENTS.md"), own, shellRule(ans), guard].filter(Boolean).map(clean).join("\n\n") + "\n";
}

// Authored skills are in the catalog only (no pin, so not in baseline.json).
function authoredSkills(chosen) {
  return readdirSync(join(repo, "catalog")).filter((f) => f.endsWith(".yaml"))
    .map((f) => read("catalog", f))
    .filter((t) => /^kind:\s*skill\s*$/m.test(t) && /^authored:\s*true\s*$/m.test(t) && !/^explicit_only:\s*true\s*$/m.test(t))
    .map((t) => ({ name: t.match(/^id:\s*(\S+)/m)[1], dir: t.match(/^vendored:\s*(\S+)/m)[1] }))
    .filter((s) => chosen.includes(s.name));
}

const baseline = JSON.parse(read("skills", "baseline.json"));
let failed = false;
for (const profile of readdirSync(join(repo, "profiles"))) {
  if (!existsSync(join(repo, "profiles", profile, "profile.yaml"))) continue;
  const lim = limits(profile);
  const ans = answers(profile);
  const tools = ans.tools && ans.tools.length ? ans.tools : ["claude_code", "codex"];
  const packs = listBlock(profile, "packs");
  const rows = [];
  let biggest = 0;
  const add = (name, text) => {
    const n = tok(text);
    rows.push([`instructions (${name})`, n, lim.instructions]);
    biggest = Math.max(biggest, n); // a session loads one of these files
  };
  try {
    if (tools.includes("claude_code")) add("CLAUDE.md", instructions(profile, ans, "claude-code"));
    if (tools.includes("codex")) add("AGENTS.md", instructions(profile, ans, "codex"));
    if (tools.includes("copilot")) add("Copilot", `---\napplyTo: "**"\n---\n${instructions(profile, ans, "copilot")}`);
    if (tools.includes("gemini")) add("GEMINI.md", `${instructions(profile, ans, "")}\n${HANDOFF}\n`);
  } catch (e) {
    failed = true;
    console.log(`FAIL profile ${profile}: ${e.message}`);
    continue;
  }
  const listed = baseline.skills.filter((s) => packs.includes(s.pack) && !s.explicit_only);
  const authored = authoredSkills(listBlock(profile, "items"));
  const skillTokens = [
    ...listed.map((s) => ({ name: s.name, md: read("packs", s.pack, "skills", s.name, "SKILL.md") })),
    ...authored.map((s) => ({ name: s.name, md: read(s.dir, "SKILL.md") })),
  ].reduce((n, s) => n + tok(`${s.name}: ${frontmatter(s.md).description || ""}`), 0);
  let agentTokens = 0;
  for (const pack of packs) {
    const dir = join(repo, "packs", pack, "agents");
    if (!existsSync(dir)) continue;
    for (const f of readdirSync(dir).filter((f) => f.endsWith(".md"))) {
      const fm = frontmatter(readFileSync(join(dir, f), "utf8"));
      agentTokens += tok(`${fm.name}: ${fm.description || ""}`);
    }
  }
  rows.push(
    ["listed skills (count)", listed.length + authored.length, lim.skillCount],
    ["listed skill descriptions", skillTokens, lim.skillTokens],
    ["subagent descriptions", agentTokens, lim.agentTokens],
  );
  console.log(`\n${profile}`);
  for (const [name, value, max] of rows) {
    const ok = value <= max;
    if (!ok) failed = true;
    console.log(`  ${ok ? "ok  " : "OVER"} ${name.padEnd(28)} ${String(value).padStart(5)} / ${max}`);
  }
  console.log(`  total always-loaded ~${biggest + skillTokens + agentTokens} tokens`);
}
process.exit(failed ? 1 : 0);

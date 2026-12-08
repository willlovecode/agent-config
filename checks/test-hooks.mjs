// Tests enforcement/hooks: git-guard against the case lists, stop-checks through its states.
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, appendFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const repo = join(dirname(fileURLToPath(import.meta.url)), "..");
const hooks = join(repo, "enforcement", "hooks");
let failures = 0;
const run = (script, input, args = []) =>
  spawnSync(process.execPath, [join(hooks, script), ...args], { input, encoding: "utf8" }).stdout;

// Each line is "D|..." (must deny) or "A|..." (must allow); lines without "|" are skipped.
function readCases(name) {
  const cases = [];
  for (const line of readFileSync(join(hooks, "test", name), "utf8").split("\n")) {
    const l = line.replace(/\r+$/, "");
    const bar = l.indexOf("|");
    if (bar >= 0) cases.push([l.slice(0, bar), l.slice(bar + 1)]);
  }
  return cases;
}
const guard = (name, want, input, label = input) => {
  const got = run("git-guard.mjs", input) ? "D" : "A";
  if (got !== want) { failures++; console.log(`FAIL ${name}: want ${want}, got ${got}: ${label}`); }
};

// Command lists: the text after "|" is a Bash command.
for (const file of ["git-guard-cases.txt", "delete-guard-cases.txt"]) {
  const cases = readCases(file);
  for (const [want, command] of cases) guard(file, want, JSON.stringify({ tool_name: "Bash", tool_input: { command } }), command);
  console.log(`${file}: ${cases.length} cases`);
}
// Hook inputs: the text after "|" is the raw stdin (Claude Code, Codex and context-mode shapes, bad input).
const inputs = readCases("hook-input-cases.txt");
for (const [want, input] of inputs) guard("hook-input-cases.txt", want, input);
// JSON nesting deeper than 10000 is unreadable input and denies, even in a field the guard ignores.
const nested = (n) => `{"tool_input":{"command":"ls","x":${"[".repeat(n)}${"]".repeat(n)}}}`;
guard("nesting", "A", nested(9998), "depth 10000");
guard("nesting", "D", nested(9999), "depth 10001");
// A crash inside the guard must still deny (fail closed): an argv array nested too deep to walk.
guard("crash", "D", `{"tool_input":{"command":${"[".repeat(9000)}"git push"${"]".repeat(9000)}}}`, "argv nested 9000 deep");
console.log(`hook-input-cases.txt: ${inputs.length + 3} cases`);

// Output format: exactly what the Go hook wrote, one JSON line.
const exact = (input, reason) => {
  const want = `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":${JSON.stringify(reason)}}}\n`;
  const got = run("git-guard.mjs", JSON.stringify({ tool_input: { command: input } }));
  if (got !== want) { failures++; console.log(`FAIL output format:\n  want ${want}  got  ${got}`); }
};
exact("git push", "Blocked by agent-config git-guard: git push is not allowed for agents. Ask the user to run it themselves.");
exact("rm -rf $HOME",
  'Blocked by agent-config git-guard: a recursive delete of "$HOME", whose path contains a variable or substitution. ' +
  "Print the resolved path first (echo, ls), then delete only that literal path inside the project or scratch folder, or ask the user.");
exact('rm -rf "C:\\Users\\al\tice"',
  'Blocked by agent-config git-guard: a recursive delete of "C:\\\\Users\\\\al\\tice", a root, home, drive or system folder. ' +
  "Print the resolved path first (echo, ls), then delete only that literal path inside the project or scratch folder, or ask the user.");
{
  const got = run("git-guard.mjs", "not json");
  const want = '{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":' +
    '"agent-config git-guard could not read the hook input, so it blocked the command. Ask the user."}}\n';
  if (got !== want) { failures++; console.log(`FAIL output format (bad input): ${got}`); }
}
console.log("git-guard output: 4 cases");

// stop-checks: a throwaway repo whose check fails when app.txt contains BAD.
const dir = mkdtempSync(join(tmpdir(), "stop-checks-"));
const git = (...a) => spawnSync("git", ["-C", dir, ...a], { encoding: "utf8" });
git("init", "-q");
writeFileSync(join(dir, "app.txt"), "ok\n");
writeFileSync(join(dir, "check.js"), "const s=require('fs').readFileSync('app.txt','utf8');if(/BAD/.test(s)){console.error('found BAD');process.exit(1)}");
git("add", "-A");
git("-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "init");
const stop = (active) => run("stop-checks.mjs", JSON.stringify({ cwd: dir, stop_hook_active: active }), ["node check.js", "60"]);
const expect = (name, out, block) => {
  const blocked = /"decision":"block"/.test(out);
  if (blocked !== block) { failures++; console.log(`FAIL stop-checks: ${name}`); }
};
expect("clean tree passes", stop(false), false);
expect("unchanged tree is cached", stop(false), false);
appendFileSync(join(dir, "app.txt"), "BAD\n");
expect("failure blocks", stop(false), true);
expect("retry 1 still blocks", stop(true), true);
expect("retry 2 gives up", stop(true), false);
expect("fresh stop blocks again", stop(false), true);
writeFileSync(join(dir, "app.txt"), "ok\n");
writeFileSync(join(dir, "new.txt"), "x\n");
expect("untracked file, passing", stop(false), false);
rmSync(dir, { recursive: true, force: true });
console.log("stop-checks: 7 states");

console.log(failures ? `${failures} failure(s)` : "all hook tests passed");
process.exit(failures ? 1 : 0);

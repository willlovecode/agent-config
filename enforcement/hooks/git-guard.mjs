// PreToolUse guard for Claude Code (Bash, PowerShell, context-mode's ctx_execute and ctx_batch)
// and Codex (Bash). Denies git push, git reset --hard and git clean (dry runs allowed), and
// recursive deletes of a variable path or of a root, home, drive or system folder.
// A best-effort tripwire, not a sandbox: git aliases, scripts written to disk
// and commands computed at run time get past it.
// A port of the Go hook `agtk hook git-guard`, decision for decision; no dependencies, Node 18+.

// Words that may stand before a command without changing which program runs.
const PREFIX = new Set(["sudo", "env", "command", "exec", "nohup", "time", "xargs", "call", "start", "."]);
const GIT_OPTS_WITH_ARG = new Set(["-c", "-C", "--git-dir", "--work-tree", "--namespace", "--exec-path", "--config-env"]);

// \s is JavaScript's: it includes \v and the Unicode spaces PowerShell also splits on.
// [^\n] stands for Go's ".", which unlike JavaScript's also matches \r, U+2028 and U+2029.
const tokenRe = /((?:"(?:\\[^\n]|[^"\\])*"|'[^']*'|[^\s;&|(){}"'])+)|(&&|\|\||[;&|(){}\n])/gu;
const quoteRe = /"((?:\\[^\n]|[^"\\])*)"|'([^']*)'/gu;
const gitRe = /(^|[\\/])git(\.exe)?$/iu;
const shellRe = /^(-[a-z]*c|\/c|-com(mand)?|iex|invoke-expression)$/iu;
const encodedRe = /^-e(c|nc|ncodedcommand)?$/iu;
const base64Re = /^[A-Za-z0-9+\/=]{8,}$/;
// Go's base64.StdEncoding: padded, "=" only at the end.
const strictBase64Re = /^(?:[A-Za-z0-9+\/]{4})*(?:[A-Za-z0-9+\/]{2}==|[A-Za-z0-9+\/]{3}=)?$/;
const assignRe = /^\w+=/;
const shortRe = /^-[a-zA-Z]+$/;

// Go's strings.ToLower maps U+0130 to a plain i; JavaScript adds a combining dot.
const lower = (s) => s.replace(/\u0130/g, "i").toLowerCase();
// Lone surrogates become U+FFFD, as Go's JSON and UTF-16 decoders do.
const wellFormed = (s) => s.replace(/[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/g, "\uFFFD");

// Splits like a shell: adjacent quoted and bare pieces join into one word (git p"ush" -> push).
function tokenize(s) {
  const tokens = [];
  for (const m of s.matchAll(tokenRe)) {
    if (m[2]) {
      tokens.push({ text: m[2], sep: true });
      continue;
    }
    const word = m[1];
    tokens.push({ text: word.replace(quoteRe, (q) => q.slice(1, -1)), quoted: word[0] === '"' || word[0] === "'", sep: false });
  }
  return tokens;
}

function cleanIsDryRun(rest) {
  for (let i = 0; i < rest.length; i++) {
    const a = rest[i];
    if (a === "--") return false;
    if (a === "-e" || a === "--exclude") { i++; continue; }
    if (a.startsWith("--exclude=")) continue;
    if (a === "--dry-run") return true;
    if (shortRe.test(a) && a.slice(1).split("e")[0].includes("n")) return true; // after -e comes its value
  }
  return false;
}

function decodeUTF16LE(buf) {
  return wellFormed(buf.subarray(0, buf.length - (buf.length % 2)).toString("utf16le"));
}

// Returns what a command would run that the guard forbids ("git push", ...), or "".
function checkGit(command, depth = 0) {
  if (depth > 3) return "";
  const tokens = tokenize(command);
  let cmdPos = true; // is the current token where a command name goes?
  let wrapper = false;
  for (let i = 0; i < tokens.length; i++) {
    const t = tokens[i];
    if (t.sep) {
      cmdPos = true;
      wrapper = false;
      continue;
    }
    if (i > 0 && !tokens[i - 1].sep) {
      const prev = tokens[i - 1].text;
      // Re-scan strings handed to another shell: sh -c, bash -lc, powershell -Command, cmd /c, iex.
      if ((shellRe.test(prev) || wrapper) && t.quoted) {
        const hit = checkGit(t.text, depth + 1);
        if (hit) return hit;
      }
      if (encodedRe.test(prev) && base64Re.test(t.text) && strictBase64Re.test(t.text)) {
        const hit = checkGit(decodeUTF16LE(Buffer.from(t.text, "base64")), depth + 1);
        if (hit) return hit;
      }
    }
    if (!cmdPos && !wrapper) continue;
    if (cmdPos) {
      if (PREFIX.has(lower(t.text)) || assignRe.test(t.text) || t.text.startsWith("-")) continue;
      cmdPos = false;
      if (wrapperRe.test(t.text)) {
        // wsl, ssh, docker...: the command comes after options of their own, so
        // every later word of this segment may be the program that runs.
        wrapper = true;
        continue;
      }
    }
    const isDel = delRe.test(t.text);
    if (!isDel && !gitRe.test(t.text)) continue;
    const args = [];
    for (let j = i + 1; j < tokens.length && !tokens[j].sep; j++) args.push(tokens[j].text);
    if (isDel) {
      const hit = checkDelete(args);
      if (hit) return hit;
      continue;
    }
    let k = 0;
    while (k < args.length && args[k].startsWith("-")) {
      const eq = args[k].indexOf("=");
      const opt = eq < 0 ? args[k] : args[k].slice(0, eq);
      k += GIT_OPTS_WITH_ARG.has(opt) && eq < 0 ? 2 : 1;
    }
    const sub = k < args.length ? lower(args[k]) : "";
    const rest = args.slice(k + 1);
    if (sub === "push") return "git push";
    if (sub === "reset" && rest.includes("--hard")) return "git reset --hard";
    if (sub === "clean" && !cleanIsDryRun(rest)) return "git clean";
  }
  return "";
}

// Delete guard: recursive deletes are denied when a target is not a plain, literal path inside
// a project: a variable or substitution (it can expand to something else than intended, or
// to nothing, and wsl.exe even expands it once more before a script runs), or a place whose
// loss is not recoverable (a root, a home directory, a drive, a system folder, a bare * or .).
const delRe = /(^|[\\/])(rm|rmdir|rd|del|erase|ri|remove-item)(\.exe)?$/iu;
const wrapperRe = /(^|[\\/])(wsl|ssh|docker|podman|kubectl|nsenter|chroot)(\.exe)?$/iu;
// rm -rf, rm -r, rm --recursive, Remove-Item -Recurse (and any other flag with an r: a false
// positive only matters when a target is risky), cmd's rd /s and del /s.
const recurseRe = /^(-[A-Za-z]*[rR][A-Za-z]*|--recursive|\/[sS])$/;
const cmdFlagRe = /^\/[A-Za-z]$/;
const percentRe = /%[A-Za-z_][A-Za-z0-9_]*%/;
const protectedRe = new RegExp(
  "^(" +
    "|\\.|\\.\\.|\\*|\\.\\*|~|~[^/]*" + // empty = a filesystem root
    "|/(home|root|usr|etc|var|bin|sbin|lib|lib64|opt|mnt|boot|srv|dev|proc|sys|users|windows)" +
    "|/home/[^/]+|/mnt/[a-z]|/mnt/[a-z]/(users(/[^/]+)?|windows|programdata|program files( \\(x86\\))?)" +
    "|[a-z]:|[a-z]:/(users(/[^/]+)?|windows|programdata|program files( \\(x86\\))?)" +
    ")$",
  "u"
);

// Returns a description of a forbidden recursive delete, or "".
function checkDelete(args) {
  let recursive = false;
  const targets = [];
  for (const a of args) {
    if (recurseRe.test(a)) recursive = true;
    else if (!a.startsWith("-") && !cmdFlagRe.test(a)) targets.push(a);
  }
  if (!recursive) return "";
  for (const t of targets) {
    if (/[$`]/.test(t) || percentRe.test(t)) {
      return `a recursive delete of ${goQuote(t)}, whose path contains a variable or substitution`;
    }
    let p = lower(t.replace(/\\/g, "/"));
    for (;;) {
      let q = p;
      for (const suffix of ["/", "/*", "/."]) if (q.endsWith(suffix)) q = q.slice(0, -suffix.length);
      if (q === p) break;
      p = q;
    }
    if (protectedRe.test(p)) return `a recursive delete of ${goQuote(t)}, a root, home, drive or system folder`;
  }
  return "";
}

// Go's %q: printable characters as they are, the rest as Go escapes.
function goQuote(s) {
  const named = { 7: "\\a", 8: "\\b", 12: "\\f", 10: "\\n", 13: "\\r", 9: "\\t", 11: "\\v" };
  let out = '"';
  for (const ch of s) {
    const c = ch.codePointAt(0);
    if (ch === '"' || ch === "\\") out += "\\" + ch;
    else if (c === 0x20 || /[\p{L}\p{M}\p{N}\p{P}\p{S}]/u.test(ch)) out += ch;
    else if (named[c]) out += named[c];
    else if (c < 0x20 || c === 0x7f) out += "\\x" + c.toString(16).padStart(2, "0");
    else if (c < 0x10000) out += "\\u" + c.toString(16).padStart(4, "0");
    else out += "\\U" + c.toString(16).padStart(8, "0");
  }
  return out + '"';
}

// Go's fmt.Sprint of a decoded JSON value, for the words of an argv array.
function goSprint(v) {
  if (v === null) return "<nil>";
  if (typeof v === "string") return v;
  if (typeof v === "boolean") return String(v);
  if (typeof v === "number") return goFloat(v);
  if (Array.isArray(v)) return "[" + v.map(goSprint).join(" ") + "]";
  const byBytes = (a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b));
  return "map[" + Object.keys(v).sort(byBytes).map((k) => `${k}:${goSprint(v[k])}`).join(" ") + "]";
}

// Go's %v of a float64: shortest digits, exponent form below 1e-4 and from 1e+06 on.
function goFloat(n) {
  if (n === 0) return Object.is(n, -0) ? "-0" : "0";
  const sign = n < 0 ? "-" : "";
  const [mant, e] = Math.abs(n).toExponential().split("e");
  const digits = mant.replace(".", "");
  const exp = Number(e);
  if (exp < -4 || exp >= 6) {
    const m = digits.length > 1 ? `${digits[0]}.${digits.slice(1)}` : digits;
    return `${sign}${m}e${exp < 0 ? "-" : "+"}${String(Math.abs(exp)).padStart(2, "0")}`;
  }
  const dp = exp + 1;
  if (dp <= 0) return `${sign}0.${"0".repeat(-dp)}${digits}`;
  if (dp >= digits.length) return sign + digits + "0".repeat(dp - digits.length);
  return `${sign}${digits.slice(0, dp)}.${digits.slice(dp)}`;
}

// Go's encoding/json matches keys case-insensitively (with K and ſ folding to k and s); the last match wins.
function field(obj, name) {
  const fold = (s) => s.replace(/[a-z]/g, (c) => c.toUpperCase()).replace(/\u212A/g, "K").replace(/\u017F/g, "S");
  let value;
  for (const key of Object.keys(obj)) if (fold(key) === fold(name)) value = obj[key];
  return value;
}

// Go's decoder refuses JSON nested deeper than 10000.
function tooDeep(raw) {
  let depth = 0;
  let inString = false;
  for (let i = 0; i < raw.length; i++) {
    const c = raw[i];
    if (inString) {
      if (c === "\\") i++;
      else if (c === '"') inString = false;
    } else if (c === '"') inString = true;
    else if (c === "[" || c === "{") {
      if (++depth > 10000) return true;
    } else if (c === "]" || c === "}") depth--;
  }
  return false;
}

const allFinite = (v) =>
  typeof v === "number" ? Number.isFinite(v) : v !== null && typeof v === "object" ? Object.values(v).every(allFinite) : true;
const isObject = (v) => v !== null && typeof v === "object" && !Array.isArray(v);

// The shell code a hook input would run, or null when the input cannot be read the way Go reads it.
function candidates(raw) {
  let input;
  try {
    input = JSON.parse(raw);
  } catch {
    return null;
  }
  if (tooDeep(raw)) return null;
  if (input !== null && !isObject(input)) return null;
  const toolInput = input === null ? undefined : field(input, "tool_input");
  if (toolInput != null && !isObject(toolInput)) return null;
  const get = (name) => (toolInput == null ? undefined : field(toolInput, name));
  const command = get("command");
  // context-mode's sandbox tools run shell code outside Bash: ctx_execute takes code, ctx_batch commands.
  const code = get("code") ?? "";
  const commands = get("commands") ?? [];
  if (typeof code !== "string") return null;
  if (!Array.isArray(commands) || commands.some((c) => c !== null && typeof c !== "string")) return null;

  const out = [];
  if (typeof command === "string" || command === null) out.push(command ?? "");
  else if (Array.isArray(command) && allFinite(command)) {
    // An argv array: check it joined, and each element alone, since
    // ["bash", "-lc", "git push"] hands its last element to a shell.
    const words = command.map(goSprint);
    out.push(words.join(" "), ...words);
  } else if (code === "" && commands.length === 0) return []; // not a shell call
  if (code !== "") out.push(code);
  for (const c of commands) out.push(c ?? "");
  return out.map(wellFormed);
}

// Writes what Go's json.Encoder writes: U+2028 and U+2029 escaped, one line.
function deny(reason) {
  const json = JSON.stringify({
    hookSpecificOutput: { hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: reason },
  });
  process.stdout.write(json.replace(/\u2028/g, "\\u2028").replace(/\u2029/g, "\\u2029") + "\n");
}

function guard(raw) {
  const list = candidates(raw);
  if (list === null) {
    deny("agent-config git-guard could not read the hook input, so it blocked the command. Ask the user.");
    return;
  }
  for (const c of list) {
    const hit = checkGit(c);
    if (!hit) continue;
    if (hit.startsWith("a recursive delete")) {
      deny(
        `Blocked by agent-config git-guard: ${hit}. Print the resolved path first (echo, ls), ` +
          "then delete only that literal path inside the project or scratch folder, or ask the user."
      );
    } else deny(`Blocked by agent-config git-guard: ${hit} is not allowed for agents. Ask the user to run it themselves.`);
    return;
  }
}

let raw = "";
process.stdin.setEncoding("utf8");
process.stdin.on("data", (d) => (raw += d));
// Fail closed: a crash inside the guard (for example input nested too deep to walk) denies
// instead of exiting non-zero, which Claude Code would treat as a non-blocking error.
process.stdin.on("end", () => {
  try {
    guard(raw);
  } catch {
    deny("agent-config git-guard could not read the hook input, so it blocked the command. Ask the user.");
  }
});

// Package secrets finds credentials the agents saved into their own settings files.
//
// Claude Code's "Yes, and don't ask again" stores the approved command verbatim as a
// permission rule in .claude/settings.local.json, secret included, and that file ends up in
// git more often than it should (Apiiro, 2026-11: 1,122 of 104,185 public copies held a real
// secret). Findings print the file, line and kind, never the value.
package secrets

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type rule struct {
	kind string
	re   *regexp.Regexp
}

var rules = []rule{
	{"provider key", regexp.MustCompile(`sk-[A-Za-z0-9_-]{20,}|ghp_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9-]{10,}|npm_[A-Za-z0-9]{30,}|AIza[0-9A-Za-z_-]{35}`)},
	{"password in URL", regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s/:@"']+:([^\s/@"']+)@`)},
	{"bearer token", regexp.MustCompile(`(?i)bearer\s+([A-Za-z0-9._~+/=-]{16,})`)},
	{"assigned secret", regexp.MustCompile(`(?i)(?:password|passwd|pwd|secret|token|api[_-]?key)\s*[=:]\s*\\?["']?([^\s"'\\]{4,})`)},
	{"password flag", regexp.MustCompile(`(?:sshpass\s+-p|mysql\s+.*?\s-p)\s*([^\s"'\\]{3,})`)},
}

// placeholder reports values that only name a variable or stand in for one.
func placeholder(v string) bool {
	lv := strings.ToLower(v)
	switch {
	case strings.ContainsAny(v, "$%<>{}"), strings.HasPrefix(v, "*"), strings.HasPrefix(v, "..."):
		return true
	}
	switch lv {
	case "xxx", "xxxx", "changeme", "password", "secret", "token", "example", "null", "true", "false", "none", "redacted":
		return true
	}
	return false
}

// Finding is one suspected secret. Value is never stored.
type Finding struct {
	File, Kind string
	Line       int
	Tracked    bool // git tracks the file, so the secret is in history
	Ignored    bool // git ignores the file
}

// scanFile reports findings in one file.
func scanFile(path string) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Finding
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		for _, r := range rules {
			for _, m := range r.re.FindAllStringSubmatch(line, -1) {
				v := m[0]
				if len(m) > 1 {
					v = m[1]
				}
				if placeholder(v) {
					continue
				}
				out = append(out, Finding{File: path, Kind: r.kind, Line: n})
				break // one finding per rule per line is enough
			}
		}
	}
	return out, sc.Err()
}

func git(dir string, args ...string) bool {
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	return c.Run() == nil
}

// settingsFile reports the agent settings files that can hold approved commands.
func settingsFile(path string) bool {
	dir, base := filepath.Base(filepath.Dir(path)), filepath.Base(path)
	switch dir {
	case ".claude":
		return base == "settings.json" || base == "settings.local.json"
	case ".codex":
		return base == "hooks.json"
	}
	return false
}

const maxDepth = 6

var skipDirs = map[string]bool{".git": true, "node_modules": true, ".venv": true, "target": true, "dist": true, "build": true}

// Scan walks roots for agent settings files and reports suspected secrets to w.
// It returns the findings; w gets one line per finding and never a value.
func Scan(roots []string, w io.Writer) ([]Finding, error) {
	var all []Finding
	seen := map[string]bool{}
	scanned := 0
	for _, root := range roots {
		root, err := filepath.Abs(root)
		if err != nil {
			return all, err
		}
		base := strings.Count(root, string(filepath.Separator))
		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // unreadable folder: skip it
			}
			if d.IsDir() {
				if skipDirs[d.Name()] || strings.Count(p, string(filepath.Separator))-base > maxDepth {
					return filepath.SkipDir
				}
				return nil
			}
			if !settingsFile(p) || seen[p] {
				return nil
			}
			seen[p] = true
			scanned++
			found, err := scanFile(p)
			if err != nil {
				return nil
			}
			if len(found) > 0 {
				dir := filepath.Dir(p)
				tracked := git(dir, "ls-files", "--error-unmatch", p)
				ignored := git(dir, "check-ignore", "-q", p)
				for i := range found {
					found[i].Tracked, found[i].Ignored = tracked, ignored
				}
				all = append(all, found...)
			}
			return nil
		})
		if err != nil {
			return all, err
		}
	}
	for _, f := range all {
		state := "not ignored by git"
		switch {
		case f.Tracked:
			state = "TRACKED by git, so it is in history"
		case f.Ignored:
			state = "git-ignored"
		}
		fmt.Fprintf(w, "FOUND %s:%d  %s  (%s)\n", f.File, f.Line, f.Kind, state)
	}
	fmt.Fprintf(w, "secrets: %d agent settings file(s) scanned, %d finding(s)\n", scanned, len(all))
	if len(all) > 0 {
		fmt.Fprintln(w, "Rotate every credential listed, then delete the rule and untrack the file (git rm --cached). Approve patterns like Bash(npm run:*) and pass secrets as $VAR.")
	}
	return all, nil
}

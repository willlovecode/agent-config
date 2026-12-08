// Package terminal captures the terminal setup (Windows Terminal, PowerShell and Bash
// profiles, git config) at home, split into a common part that may go to any machine
// and a home-only part, and leaves out anything that looks like a secret.
package terminal

import (
	"path/filepath"
	"regexp"
	"strings"
)

type NoteKind string

const (
	Moved   NoteKind = "moved to the home part"
	Dropped NoteKind = "left out: may hold a secret"
	Omitted NoteKind = "left out: machine-specific"
)

// Note tells the user what did not go into the common part, and why.
type Note struct {
	File string
	Line int // first line of the block, 0 when the file has no lines (JSON)
	Kind NoteKind
	Why  string
}

// Filter recognises personal and secret text.
type Filter struct {
	personal []struct {
		re  *regexp.Regexp
		why string
	}
}

var emailRe = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`)

// secretRe matches an assignment to a credential-like name, or a token in a known format.
var secretRe = regexp.MustCompile(`(?i)(passw\w*|secret|token|api[_-]?key|credential|private[_-]?key)\w*["']?\s*[:=]` +
	`|\bgh[pousr]_[A-Za-z0-9]{20,}|\bsk-[A-Za-z0-9_-]{20,}|\bxox[abp]-[A-Za-z0-9-]{10,}`)

// NewFilter treats the home folder (in Windows, forward-slash and Git Bash spelling),
// the user name, e-mail addresses, the git identity and the extra regexps as personal.
func NewFilter(home string, extra []string, identity ...string) *Filter {
	f := &Filter{}
	add := f.add
	if home != "" {
		win := filepath.Clean(home)
		slash := strings.ReplaceAll(win, `\`, "/")
		jsonEscaped := strings.ReplaceAll(win, `\`, `\\`) // as it appears inside JSON strings
		paths := []string{regexp.QuoteMeta(win), regexp.QuoteMeta(slash), regexp.QuoteMeta(jsonEscaped)}
		if len(slash) > 2 && slash[1] == ':' { // C:/Users/x -> /c/Users/x
			paths = append(paths, regexp.QuoteMeta("/"+strings.ToLower(slash[:1])+slash[2:]))
		}
		add(`(?i)`+strings.Join(paths, "|"), "home folder")
		if user := filepath.Base(win); len(user) > 2 {
			add(`(?i)\b`+regexp.QuoteMeta(user)+`\b`, "user name")
		}
	}
	for _, id := range identity {
		if id != "" {
			add(`(?i)`+regexp.QuoteMeta(id), "git identity")
		}
	}
	for _, m := range extra {
		add(m, "marker "+m)
	}
	return f
}

// Personal says why text is personal, or "" when it is not.
func (f *Filter) Personal(text string) string {
	for _, p := range f.personal {
		if p.re.MatchString(text) {
			return p.why
		}
	}
	if emailRe.MatchString(text) {
		return "e-mail address"
	}
	return ""
}

// Secret reports text that may hold a credential.
func (f *Filter) Secret(text string) bool { return secretRe.MatchString(text) }

// AddNames treats each name as a personal word. Names under 3 letters are skipped:
// "vs" or "pf" would also match ordinary text.
func (f *Filter) AddNames(why string, names []string) {
	for _, n := range names {
		if len(n) >= 3 {
			f.add(`(?i)\b`+regexp.QuoteMeta(n)+`\b`, why)
		}
	}
}

func (f *Filter) add(pattern, why string) {
	if re, err := regexp.Compile(pattern); err == nil {
		f.personal = append(f.personal, struct {
			re  *regexp.Regexp
			why string
		}{re, why})
	}
}

// SSHHosts returns the host aliases named in an ssh config, without patterns.
func SSHHosts(config string) []string {
	var hosts []string
	for _, line := range strings.Split(config, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "Host") {
			continue
		}
		for _, h := range fields[1:] {
			if !strings.ContainsAny(h, "*?!") {
				hosts = append(hosts, h)
			}
		}
	}
	return hosts
}

// ProjectNames returns the first column of every table in projects.md.
func ProjectNames(md string) []string {
	var names []string
	for _, line := range strings.Split(md, "\n") {
		cells := strings.Split(strings.TrimSpace(line), "|")
		if len(cells) < 3 || cells[0] != "" {
			continue
		}
		name := strings.Trim(strings.TrimSpace(cells[1]), "`[]")
		if name == "" || name == "Project" || strings.Trim(name, "-: ") == "" {
			continue
		}
		names = append(names, name)
	}
	return names
}

// ReadRules reads a rules file: one regexp per line, blank lines and # comments skipped.
func ReadRules(text string) []string {
	var rules []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			rules = append(rules, line)
		}
	}
	return rules
}

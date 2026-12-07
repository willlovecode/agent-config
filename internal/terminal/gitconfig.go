package terminal

import (
	"strings"
)

// gitSections are the git config sections that describe how git behaves, not who
// uses it or which machine it runs on. Everything else ([user], [credential],
// [include], [safe], unknown sections) stays on the home machine.
var gitSections = map[string]bool{
	"advice": true, "alias": true, "branch": true, "color": true, "column": true,
	"commit": true, "core": true, "diff": true, "difftool": true, "fetch": true,
	"format": true, "grep": true, "help": true, "init": true, "interactive": true,
	"log": true, "merge": true, "mergetool": true, "pager": true, "pull": true,
	"push": true, "rebase": true, "rerere": true, "status": true, "tag": true,
}

// gitMachineKeys name files or programs on this machine, so they go to the home part.
var gitMachineKeys = map[string]bool{"sshcommand": true, "hookspath": true, "askpass": true}

// CaptureGitConfig keeps the known sections of a git config. A line with personal
// text goes to home under its section header, a line that may hold a secret goes
// nowhere.
func CaptureGitConfig(name, text string, f *Filter) (common, home string, notes []Note) {
	var c, h strings.Builder
	header := ""
	keep := false
	inCommon, inHome := false, false
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		n := i + 1
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			header, inCommon, inHome = line, false, false
			keep = gitSections[sectionName(trimmed)]
			if !keep {
				notes = append(notes, Note{File: name, Line: n, Kind: Omitted, Why: "section " + trimmed})
			}
			continue
		}
		if !keep || trimmed == "" {
			continue
		}
		if f.Secret(line) {
			notes = append(notes, Note{File: name, Line: n, Kind: Dropped})
			continue
		}
		out, open := &c, &inCommon
		why := f.Personal(line)
		if key, _, _ := strings.Cut(trimmed, "="); why == "" && gitMachineKeys[strings.ToLower(strings.TrimSpace(key))] {
			why = "names a file on this machine"
		}
		if why != "" {
			notes = append(notes, Note{File: name, Line: n, Kind: Moved, Why: why})
			out, open = &h, &inHome
		}
		if !*open {
			out.WriteString(header + "\n")
			*open = true
		}
		out.WriteString(line + "\n")
	}
	return c.String(), h.String(), notes
}

// sectionName turns `[diff "lfs"]` into "diff".
func sectionName(header string) string {
	s := strings.Trim(header, "[] \t")
	if i := strings.IndexAny(s, " \t\"."); i >= 0 {
		s = s[:i]
	}
	return strings.ToLower(s)
}

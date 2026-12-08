package install

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/willlovecode/agent-config/internal/analyze"
	"github.com/willlovecode/agent-config/internal/catalog"
	"github.com/willlovecode/agent-config/internal/ojson"
	"github.com/willlovecode/agent-config/internal/terminal"
)

// terminal applies the captured terminal setup: every machine gets the common part,
// a private device (answers.use personal) also gets the home part.
func (a *applier) terminal(_ []*catalog.Item) error {
	ans := a.Profile.Answers
	if ans.Terminal != "on" || a.Terminal == nil {
		return nil
	}
	private := ans.Use == "personal"
	if err := a.windowsTerminal(private); err != nil {
		return err
	}
	if err := a.shellFiles(private); err != nil {
		return err
	}
	if err := a.terminalTools(); err != nil {
		return err
	}
	a.fontFollowUp()
	return nil
}

// shellFiles writes each captured shell file to ~/.agtk/terminal and adds one line to
// the machine's own file that loads it, so a company profile stays as it is.
func (a *applier) shellFiles(private bool) error {
	docs := a.Documents
	if docs == "" {
		docs = filepath.Join(a.Home, "Documents")
	}
	for _, rel := range terminal.Scripts() {
		common, _ := fs.ReadFile(a.Terminal, rel)
		text := string(common)
		if private && a.TerminalHome != "" {
			if home, err := os.ReadFile(filepath.Join(a.TerminalHome, filepath.FromSlash(rel)+".home")); err == nil {
				if text != "" && !strings.HasSuffix(text, "\n") {
					text += "\n"
				}
				text += string(home)
			}
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		if err := a.writeFile(filepath.Join(StateDir(a.Home), "terminal", filepath.FromSlash(rel)), []byte(text)); err != nil {
			return err
		}
		own, load := loadLine(rel, a.Home, docs)
		if own == "" { // read by another agtk file, not by a file of the machine
			continue
		}
		old, err := os.ReadFile(own)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		// On the machine it was captured from, the own file already holds the content.
		if strings.Contains(string(old), load) || holdsEveryLine(string(old), text) {
			continue
		}
		next := string(old)
		if next != "" && !strings.HasSuffix(next, "\n") {
			next += "\n"
		}
		next += terminal.LoadMarker + "\n" + load + "\n"
		if err := a.writeFile(own, []byte(next)); err != nil {
			return err
		}
	}
	return nil
}

// holdsEveryLine reports whether own has every non-blank line of text, in any order and
// with any line ends: the own file of the machine text was captured from has the home
// lines in between and may have lost none but the lines the filter left out.
func holdsEveryLine(own, text string) bool {
	have := map[string]bool{}
	for _, l := range strings.Split(own, "\n") {
		have[strings.TrimSpace(l)] = true
	}
	found := false
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		if !have[l] {
			return false
		}
		found = true
	}
	return found
}

// loadLine gives the machine's own file for a captured one, and the line that loads
// the agtk copy from it; own is "" for a file only other agtk files read. The lines
// name ~ or $HOME, never this machine's home path.
func loadLine(rel, home, docs string) (own, load string) {
	copyPath := "~/.agtk/terminal/" + rel
	bashLoad := "[ -f " + copyPath + " ] && . " + copyPath
	switch {
	case rel == "starship/bash.toml": // found next to git-prompt.sh
		return "", ""
	case rel == "bash/lean.bashrc": // Windows Terminal starts Git Bash with this file
		return filepath.Join(home, ".config", "bash", "lean.bashrc"), bashLoad
	case rel == "bash/git-prompt.sh": // Git for Windows loads it instead of its own prompt
		return filepath.Join(home, ".config", "git", "git-prompt.sh"), bashLoad
	case strings.HasPrefix(rel, "powershell/"):
		parts := strings.Split(rel, "/") // powershell, edition, file
		return filepath.Join(docs, parts[1], parts[2]),
			`. "$HOME\.agtk\terminal\powershell\` + parts[1] + `\` + parts[2] + `"`
	case rel == "bash/.inputrc":
		return filepath.Join(home, ".inputrc"), "$include " + copyPath
	case rel == "git/.gitconfig":
		return filepath.Join(home, ".gitconfig"), "[include]\n\tpath = " + copyPath
	default: // bash/.bashrc, bash/.bash_profile
		return filepath.Join(home, path.Base(rel)), bashLoad
	}
}

func (a *applier) windowsTerminal(private bool) error {
	var look terminal.WTLook
	if b, err := fs.ReadFile(a.Terminal, "windows-terminal.json"); err != nil {
		return nil // nothing captured
	} else if err := json.Unmarshal(b, &look); err != nil {
		return fmt.Errorf("terminal/windows-terminal.json: %w", err)
	}
	var home terminal.WTHome
	if private && a.TerminalHome != "" {
		if b, err := os.ReadFile(filepath.Join(a.TerminalHome, "windows-terminal.home.json")); err == nil {
			if err := json.Unmarshal(b, &home); err != nil {
				return fmt.Errorf("windows-terminal.home.json: %w", err)
			}
		}
	}
	path := ""
	for _, p := range analyze.WindowsTerminalSettings(a.LocalAppData) {
		if exists(p) {
			path = p
			break
		}
	}
	if path == "" {
		a.followUps = append(a.followUps, "Windows Terminal not found: install it, start it once, then run agtk apply again")
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s, err := ojson.Parse(analyze.StripJSONC(b))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	profiles, ok := s.Get("profiles")
	if _, isObject := profiles.(*ojson.Object); ok && !isObject {
		a.followUps = append(a.followUps, "Windows Terminal uses the old profile list format; open its settings once so it updates, then run agtk apply again")
		return nil
	}

	defaults := s.Child("profiles").Child("defaults")
	setKeys(defaults, look.Defaults)
	upsert(s, "schemes", "name", look.Schemes)
	upsert(s, "themes", "name", look.Themes)
	upsert(s, "actions", "id", look.Actions)
	upsert(s, "keybindings", "id", look.Keybindings)
	for _, k := range sortedKeys(look.Globals) {
		s.Set(k, ojson.FromValue(look.Globals[k]))
	}
	for _, k := range sortedKeys(home.Defaults) {
		defaults.Set(k, ojson.FromValue(home.Defaults[k]))
	}
	for _, where := range sortedKeys(home.Moved) {
		list, _ := json.Marshal(home.Moved[where])
		switch where {
		case "schemes", "themes":
			upsert(s, where, "name", list)
		case "actions", "keybindings":
			upsert(s, where, "id", list)
		case "profiles.defaults":
			for _, v := range home.Moved[where] {
				setKeys(defaults, v)
			}
		default: // a global setting
			if n := len(home.Moved[where]); n > 0 {
				s.Set(where, ojson.FromValue(home.Moved[where][n-1]))
			}
		}
	}

	a.leanGitBash(s)

	shell := a.Profile.Answers.DefaultShell
	if shell == "" {
		shell = look.DefaultProfileName
	}
	if shell != "" {
		if guid := profileGUID(s, shell); guid != "" {
			s.Set("defaultProfile", guid)
		} else {
			a.followUps = append(a.followUps, fmt.Sprintf("Windows Terminal has no %q profile; the default profile was left as it was", shell))
		}
	}
	return a.writeJSON(path, s)
}

const (
	// leanArgs start Git Bash with the lean setup: no login shell, so Git for Windows'
	// /etc/profile (~300 ms of process starts) is skipped.
	leanArgs = "--rcfile ~/.config/bash/lean.bashrc -i"
	// gitBashGUID is the guid of a Git Bash profile agtk adds, fixed so a rerun finds it.
	gitBashGUID = "{5b1c3d2e-7a41-4f0e-9c6d-2e8f1a7b4c10}"
)

// leanGitBash points the Git Bash profile at the lean start, keeping its bash.exe, or
// adds the profile when Git for Windows is in its usual place. Only when the captured
// setup has the lean start.
func (a *applier) leanGitBash(s *ojson.Object) {
	if _, err := fs.Stat(a.Terminal, "bash/lean.bashrc"); err != nil {
		return
	}
	profiles := s.Child("profiles")
	list := profiles.List("list")
	for _, p := range list {
		obj, ok := p.(*ojson.Object)
		if !ok || idOf(obj, "name") != "Git Bash" {
			continue
		}
		exe := bashExe(idOf(obj, "commandline"))
		if exe == "" {
			exe = a.findGitBash()
		}
		if exe == "" {
			a.followUps = append(a.followUps, "Git Bash profile: bash.exe not found, so it still starts as before")
			return
		}
		obj.Set("commandline", `"`+exe+`" `+leanArgs)
		return
	}
	exe := a.findGitBash()
	if exe == "" {
		a.followUps = append(a.followUps, "Git for Windows not found: install it, then run agtk apply again to add the Git Bash profile")
		return
	}
	git := filepath.Dir(filepath.Dir(exe))
	// Newer Git for Windows keeps its files under ucrt64 instead of mingw64.
	icon := filepath.Join(git, "ucrt64", "share", "git", "git-for-windows.ico")
	if !exists(icon) {
		icon = filepath.Join(git, "mingw64", "share", "git", "git-for-windows.ico")
	}
	profiles.Set("list", append(list, ojson.Obj(
		"guid", gitBashGUID,
		"name", "Git Bash",
		"commandline", `"`+exe+`" `+leanArgs,
		"icon", icon,
		"startingDirectory", "%USERPROFILE%",
	)))
}

// bashExe is the Git for Windows launcher (<git>\bin\bash.exe) a profile's command line
// starts, or "" for another program. usr\bin\bash.exe does not count: it sets no MSYSTEM
// or PATH, which lean.bashrc leaves to the launcher.
func bashExe(commandline string) string {
	exe := commandline
	if rest, ok := strings.CutPrefix(commandline, `"`); ok {
		exe, _, _ = strings.Cut(rest, `"`)
	} else {
		exe, _, _ = strings.Cut(commandline, " ")
	}
	// Split by hand: on Linux, where CI also runs the tests, filepath knows no backslash.
	parts := strings.FieldsFunc(exe, func(r rune) bool { return r == '\\' || r == '/' })
	n := len(parts)
	if n < 3 || !strings.EqualFold(parts[n-1], "bash.exe") || !strings.EqualFold(parts[n-2], "bin") ||
		strings.EqualFold(parts[n-3], "usr") {
		return ""
	}
	return exe
}

// findGitBash looks for Git for Windows' bash.exe where its installer puts it, for all
// users or for one.
func (a *applier) findGitBash() string {
	var dirs []string
	if a.ProgramFiles != "" {
		dirs = append(dirs, filepath.Join(a.ProgramFiles, "Git"))
	}
	if a.LocalAppData != "" {
		dirs = append(dirs, filepath.Join(a.LocalAppData, "Programs", "Git"))
	}
	for _, d := range dirs {
		if p := filepath.Join(d, "bin", "bash.exe"); exists(p) {
			return p
		}
	}
	return ""
}

// setKeys sets each key of the JSON object raw on o.
func setKeys(o *ojson.Object, raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	v, err := ojson.Parse(raw)
	if err != nil {
		return
	}
	for _, k := range v.Keys() {
		val, _ := v.Get(k)
		o.Set(k, val)
	}
}

// upsert adds each element of the JSON array raw to the list under key, replacing an
// element with the same id field; elements without one are added unless already there.
func upsert(s *ojson.Object, key, id string, raw json.RawMessage) {
	var add []json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &add) != nil || len(add) == 0 {
		return
	}
	list := s.List(key)
	for _, r := range add {
		v := ojson.FromValue(r)
		obj, _ := v.(*ojson.Object)
		replaced := false
		for i, old := range list {
			if same(old, v) || (obj != nil && idOf(obj, id) != "" && idOf(old, id) == idOf(obj, id)) {
				list[i] = v
				replaced = true
				break
			}
		}
		if !replaced {
			list = append(list, v)
		}
	}
	s.Set(key, list)
}

func idOf(v any, field string) string {
	o, ok := v.(*ojson.Object)
	if !ok {
		return ""
	}
	s, _ := o.Get(field)
	str, _ := s.(string)
	return str
}

func same(x, y any) bool {
	a, _ := json.Marshal(x)
	b, _ := json.Marshal(y)
	return string(a) == string(b)
}

// profileGUID finds a Windows Terminal profile by name.
func profileGUID(s *ojson.Object, name string) string {
	for _, p := range s.Child("profiles").List("list") {
		if idOf(p, "name") == name {
			return idOf(p, "guid")
		}
	}
	return ""
}

func (a *applier) fontFollowUp() {
	b, err := fs.ReadFile(a.Terminal, "fonts.json")
	if err != nil {
		return
	}
	var fonts []struct{ Name, Source string }
	if json.Unmarshal(b, &fonts) != nil {
		return
	}
	for _, f := range fonts {
		msg := "install the font " + f.Name + " for your user (Windows Terminal is set to it)"
		if f.Source != "" {
			msg += " from " + f.Source
		}
		a.followUps = append(a.followUps, msg)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

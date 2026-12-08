package install

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// terminalCommon is a captured common part, as agtk terminal capture writes it.
func terminalCommon() fstest.MapFS {
	return fstest.MapFS{
		"windows-terminal.json": {Data: []byte(`{
  "default_profile_name": "Git Bash",
  "font": "MesloLGS NF",
  "defaults": {"colorScheme": "Vintage", "font": {"face": "MesloLGS NF"}},
  "schemes": [{"name": "Vintage", "background": "#000000"}],
  "actions": [{"command": "paste", "id": "User.paste"}],
  "keybindings": [{"id": "User.paste", "keys": "ctrl+v"}],
  "globals": {"theme": "dark"}
}`)},
		"fonts.json":     {Data: []byte(`[{"name": "MesloLGS NF", "source": "https://github.com/romkatv/powerlevel10k-media"}]`)},
		"bash/.bashrc":   {Data: []byte("alias ll='ls -la'\n")},
		"git/.gitconfig": {Data: []byte("[alias]\n\tst = status\n")},
		"powershell/WindowsPowerShell/Microsoft.PowerShell_profile.ps1": {Data: []byte("Set-Alias g git\n")},
		"home-only.txt": {Data: []byte(`\bfunction\s+sudo\b` + "\n")},
	}
}

const companyWT = `// company settings
{
    "defaultProfile": "{guid-ps}",
    "profiles": {
        "defaults": { "opacity": 90 },
        "list": [
            { "guid": "{guid-ps}", "name": "Windows PowerShell" },
            { "guid": "{guid-bash}", "name": "Git Bash" },
            { "guid": "{guid-corp}", "name": "Corp VPN Shell" },
        ]
    },
    "schemes": [ { "name": "Corp", "background": "#111111" } ],
    "actions": [ { "command": "copy", "id": "User.copy" } ]
}`

// terminalSetup is setup() plus a Windows Terminal with company settings and a home part.
func terminalSetup(t *testing.T, use string) (Options, string) {
	t.Helper()
	o, _ := setup(t, "A", "claude_code")
	o.Profile.Answers.Use = use
	// The terminal needs no items; company policy would refuse some of setup's.
	o.Profile.Items, o.Profile.ProjectItems = []string{"instructions-base"}, nil
	o.Profile.ClaudeModelSettings, o.Profile.CodexDefaults, o.Profile.CodexProfiles = "", "", nil
	o.Profile.Answers.Terminal = "on"
	o.Profile.Answers.DefaultShell = "Git Bash"
	o.Terminal = terminalCommon()
	o.LocalAppData = t.TempDir()
	o.Documents = filepath.Join(o.Home, "Documents")
	o.TerminalHome = t.TempDir()
	writeTest(t, filepath.Join(o.TerminalHome, "windows-terminal.home.json"),
		`{"defaults": {"elevate": true}, "moved": {"actions": [{"command": "find", "id": "User.home"}]}}`)
	writeTest(t, filepath.Join(o.TerminalHome, "bash", ".bashrc.home"), "alias h='cd ~/home'\n")
	writeTest(t, filepath.Join(o.TerminalHome, "bash", ".inputrc.home"), "set bell-style none\n") // no common part
	writeTest(t, filepath.Join(o.Documents, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"), "# company\nImport-Module Corp\n")
	writeTest(t, filepath.Join(o.Home, ".bashrc"), "export CORP=1\n")
	wt := filepath.Join(o.LocalAppData, "Microsoft", "Windows Terminal", "settings.json")
	writeTest(t, wt, companyWT)
	return o, wt
}

func writeTest(t *testing.T, p, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

type wtSettings struct {
	DefaultProfile string `json:"defaultProfile"`
	Theme          string `json:"theme"`
	Profiles       struct {
		Defaults map[string]any `json:"defaults"`
		List     []struct{ Name string }
	} `json:"profiles"`
	Schemes     []struct{ Name string }
	Actions     []struct{ ID string }
	Keybindings []struct{ ID, Keys string }
}

func readWT(t *testing.T, p string) wtSettings {
	t.Helper()
	var s wtSettings
	if err := json.Unmarshal([]byte(read(t, p)), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func names[T any](list []T, name func(T) string) []string {
	var out []string
	for _, v := range list {
		out = append(out, name(v))
	}
	return out
}

func TestTerminalMergesTheLookIntoTheCompanySettings(t *testing.T) {
	o, wt := terminalSetup(t, "company")
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	s := readWT(t, wt)
	profiles := names(s.Profiles.List, func(p struct{ Name string }) string { return p.Name })
	if len(profiles) != 3 || profiles[2] != "Corp VPN Shell" {
		t.Errorf("the company's profiles must stay: %v", profiles)
	}
	if s.DefaultProfile != "{guid-bash}" {
		t.Errorf("defaultProfile = %q, want the Git Bash profile's GUID", s.DefaultProfile)
	}
	d := s.Profiles.Defaults
	if d["opacity"] != float64(90) || d["colorScheme"] != "Vintage" || d["font"] == nil {
		t.Errorf("defaults = %v", d)
	}
	if _, ok := d["elevate"]; ok {
		t.Error("a work machine must not get elevate")
	}
	if got := names(s.Schemes, func(v struct{ Name string }) string { return v.Name }); len(got) != 2 || got[0] != "Corp" || got[1] != "Vintage" {
		t.Errorf("schemes = %v", got)
	}
	if got := names(s.Actions, func(v struct{ ID string }) string { return v.ID }); len(got) != 2 || got[0] != "User.copy" || got[1] != "User.paste" {
		t.Errorf("actions = %v (no home actions on a work machine)", got)
	}
	if len(s.Keybindings) != 1 || s.Keybindings[0].Keys != "ctrl+v" || s.Theme != "dark" {
		t.Errorf("keybindings = %v, theme = %q", s.Keybindings, s.Theme)
	}

	before := read(t, wt)
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	if read(t, wt) != before {
		t.Error("a second apply must not change settings.json")
	}
}

func TestTerminalOnAPrivateDeviceAddsTheHomePart(t *testing.T) {
	o, wt := terminalSetup(t, "personal")
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	s := readWT(t, wt)
	if s.Profiles.Defaults["elevate"] != true {
		t.Errorf("defaults = %v, want elevate from the home part", s.Profiles.Defaults)
	}
	if got := names(s.Actions, func(v struct{ ID string }) string { return v.ID }); len(got) != 3 || got[2] != "User.home" {
		t.Errorf("actions = %v", got)
	}
}

const psLoad = `. "$HOME\.agtk\terminal\powershell\WindowsPowerShell\Microsoft.PowerShell_profile.ps1"`

func TestTerminalShellProfilesGetOneLineThatLoadsTheAgtkCopy(t *testing.T) {
	o, _ := terminalSetup(t, "company")
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	managed := filepath.Join(o.Home, ".agtk", "terminal")
	if got := read(t, filepath.Join(managed, "bash", ".bashrc")); got != "alias ll='ls -la'\n" {
		t.Errorf("agtk copy of .bashrc = %q (no home part on a work machine)", got)
	}
	ps := filepath.Join(o.Documents, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1")
	checks := map[string]struct{ before, line string }{
		ps:                                  {"# company\nImport-Module Corp\n", psLoad},
		filepath.Join(o.Home, ".bashrc"):    {"export CORP=1\n", "[ -f ~/.agtk/terminal/bash/.bashrc ] && . ~/.agtk/terminal/bash/.bashrc"},
		filepath.Join(o.Home, ".gitconfig"): {"", "\tpath = ~/.agtk/terminal/git/.gitconfig"},
	}
	for path, c := range checks {
		got := read(t, path)
		if !strings.HasPrefix(got, c.before) || strings.Count(got, c.line) != 1 {
			t.Errorf("%s =\n%s\nwant the old text, then %q once", path, got, c.line)
		}
	}
	if _, err := os.Stat(filepath.Join(o.Home, ".inputrc")); !os.IsNotExist(err) {
		t.Error("a file with only a home part must not reach a work machine")
	}
	if _, err := os.Stat(filepath.Join(managed, "home-only.txt")); !os.IsNotExist(err) {
		t.Error("home-only.txt is capture's own file, not part of the setup")
	}

	before := map[string]string{}
	for path := range checks {
		before[path] = read(t, path)
	}
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	for path, text := range before {
		if read(t, path) != text {
			t.Errorf("a second apply changed %s", path)
		}
	}
}

func TestTerminalShellProfilesOnAPrivateDeviceIncludeTheHomePart(t *testing.T) {
	o, _ := terminalSetup(t, "personal")
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	managed := filepath.Join(o.Home, ".agtk", "terminal")
	if got := read(t, filepath.Join(managed, "bash", ".bashrc")); got != "alias ll='ls -la'\nalias h='cd ~/home'\n" {
		t.Errorf("agtk copy of .bashrc = %q", got)
	}
	if got := read(t, filepath.Join(managed, "bash", ".inputrc")); got != "set bell-style none\n" {
		t.Errorf("agtk copy of .inputrc = %q", got)
	}
	if got := read(t, filepath.Join(o.Home, ".inputrc")); !strings.Contains(got, "$include ~/.agtk/terminal/bash/.inputrc") {
		t.Errorf(".inputrc = %q", got)
	}
}

func TestTerminalUndoRestoresEveryFile(t *testing.T) {
	o, wt := terminalSetup(t, "personal")
	ps := filepath.Join(o.Documents, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1")
	kept := map[string]string{wt: companyWT, ps: "# company\nImport-Module Corp\n", filepath.Join(o.Home, ".bashrc"): "export CORP=1\n"}
	created := []string{filepath.Join(o.Home, ".gitconfig"), filepath.Join(o.Home, ".inputrc"),
		filepath.Join(o.Home, ".agtk", "terminal", "bash", ".bashrc")}
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	for path, text := range kept {
		if read(t, path) == text {
			t.Fatalf("apply did not change %s, so undo would prove nothing", path)
		}
	}
	for _, path := range created {
		read(t, path)
	}
	if err := Undo(StateDir(o.Home), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for path, text := range kept {
		if got := read(t, path); got != text {
			t.Errorf("%s after undo =\n%s\nwant\n%s", path, got, text)
		}
	}
	for _, path := range created {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s must be gone after undo (%v)", path, err)
		}
	}
}

func TestTerminalLeanGitBashFilesAreLoadedFromTheirOwnPlaces(t *testing.T) {
	o, _ := terminalSetup(t, "company")
	common := terminalCommon()
	common["bash/lean.bashrc"] = &fstest.MapFile{Data: []byte("shopt -s histappend\n")}
	common["bash/git-prompt.sh"] = &fstest.MapFile{Data: []byte("PS1='$ '\n")}
	common["starship/bash.toml"] = &fstest.MapFile{Data: []byte("add_newline = true\n")}
	o.Terminal = common
	// The machine the setup was captured on already has the prompt file itself.
	prompt := filepath.Join(o.Home, ".config", "git", "git-prompt.sh")
	writeTest(t, prompt, "PS1='$ '\n")
	lean := filepath.Join(o.Home, ".config", "bash", "lean.bashrc")
	toml := filepath.Join(o.Home, ".agtk", "terminal", "starship", "bash.toml")

	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	want := "# added by agtk: loads the shared terminal setup\n" +
		"[ -f ~/.agtk/terminal/bash/lean.bashrc ] && . ~/.agtk/terminal/bash/lean.bashrc\n"
	if got := read(t, lean); got != want {
		t.Errorf("lean.bashrc =\n%s\nwant\n%s", got, want)
	}
	if got := read(t, filepath.Join(o.Home, ".agtk", "terminal", "bash", "lean.bashrc")); got != "shopt -s histappend\n" {
		t.Errorf("agtk copy of lean.bashrc = %q", got)
	}
	if got := read(t, prompt); got != "PS1='$ '\n" {
		t.Errorf("git-prompt.sh already holds the content and must stay as it is, got\n%s", got)
	}
	if got := read(t, toml); got != "add_newline = true\n" {
		t.Errorf("starship config = %q", got)
	}
	for _, stray := range []string{"lean.bashrc", "git-prompt.sh", "bash.toml"} {
		if _, err := os.Stat(filepath.Join(o.Home, stray)); !os.IsNotExist(err) {
			t.Errorf("~/%s must not be written (%v)", stray, err)
		}
	}

	if err := Undo(StateDir(o.Home), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{lean, toml} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s must be gone after undo (%v)", path, err)
		}
	}
}

// wtProfiles reads the default profile and the profile list Apply wrote.
func wtProfiles(t *testing.T, wt string) (string, []map[string]any) {
	t.Helper()
	var s struct {
		DefaultProfile string `json:"defaultProfile"`
		Profiles       struct {
			List []map[string]any `json:"list"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal([]byte(read(t, wt)), &s); err != nil {
		t.Fatal(err)
	}
	return s.DefaultProfile, s.Profiles.List
}

func leanCommon() fstest.MapFS {
	common := terminalCommon()
	common["bash/lean.bashrc"] = &fstest.MapFile{Data: []byte("shopt -s histappend\n")}
	return common
}

func TestTerminalGitBashProfileStartsTheLeanShellWithItsOwnBash(t *testing.T) {
	o, wt := terminalSetup(t, "company")
	o.Terminal = leanCommon()
	writeTest(t, wt, strings.Replace(companyWT, `{ "guid": "{guid-bash}", "name": "Git Bash" }`,
		`{ "guid": "{guid-bash}", "name": "Git Bash", "commandline": "\"D:\\Tools\\Git\\bin\\bash.exe\" -li" }`, 1))

	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	def, list := wtProfiles(t, wt)
	var bash []map[string]any
	for _, p := range list {
		if p["name"] == "Git Bash" {
			bash = append(bash, p)
		}
	}
	if len(bash) != 1 || bash[0]["guid"] != "{guid-bash}" ||
		bash[0]["commandline"] != `"D:\Tools\Git\bin\bash.exe" --rcfile ~/.config/bash/lean.bashrc -i` {
		t.Errorf("Git Bash profiles = %v", bash)
	}
	if def != "{guid-bash}" {
		t.Errorf("defaultProfile = %q", def)
	}
}

func TestTerminalCreatesTheGitBashProfileWhenGitIsInstalled(t *testing.T) {
	o, wt := terminalSetup(t, "company")
	o.Terminal = leanCommon()
	writeTest(t, wt, strings.Replace(companyWT, `{ "guid": "{guid-bash}", "name": "Git Bash" },`, "", 1))
	o.ProgramFiles = t.TempDir()
	bashExe := filepath.Join(o.ProgramFiles, "Git", "bin", "bash.exe")
	writeTest(t, bashExe, "")

	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	def, list := wtProfiles(t, wt)
	var created map[string]any
	for _, p := range list {
		if p["name"] == "Git Bash" {
			created = p
		}
	}
	if created == nil || created["commandline"] != `"`+bashExe+`" --rcfile ~/.config/bash/lean.bashrc -i` ||
		created["guid"] == nil || def != created["guid"] {
		t.Errorf("created profile = %v, defaultProfile = %q", created, def)
	}
	if len(list) != 3 {
		t.Errorf("profiles = %v, want the company's two plus Git Bash", list)
	}
}

func TestTerminalBashExeTakesOnlyGitForWindowsLauncher(t *testing.T) {
	for cmd, want := range map[string]string{
		`"D:\Tools\Git\bin\bash.exe" -li`:               `D:\Tools\Git\bin\bash.exe`,
		`C:\Git\bin\bash.exe -li`:                       `C:\Git\bin\bash.exe`,
		`"C:\Program Files\Git\usr\bin\bash.exe" -i -l`: "", // sets no MSYSTEM or PATH
		`"C:\Program Files\Git\git-bash.exe"`:           "",
		`%SystemRoot%\System32\wsl.exe`:                 "",
	} {
		if got := bashExe(cmd); got != want {
			t.Errorf("bashExe(%q) = %q, want %q", cmd, got, want)
		}
	}
}

func TestTerminalAddsNoLoaderWhereTheOwnFileHoldsTheTextInPieces(t *testing.T) {
	o, _ := terminalSetup(t, "personal")
	common := terminalCommon()
	common["bash/git-prompt.sh"] = &fstest.MapFile{Data: []byte("complete -F f git\nPS1='$ '\n")}
	o.Terminal = common
	writeTest(t, filepath.Join(o.TerminalHome, "bash", "git-prompt.sh.home"), "alias h='cd ~/home'\n")
	// The machine it was captured on: home lines in between, CRLF line ends.
	prompt := filepath.Join(o.Home, ".config", "git", "git-prompt.sh")
	own := "complete -F f git\r\nalias h='cd ~/home'\r\nPS1='$ '\r\n"
	writeTest(t, prompt, own)

	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	if got := read(t, prompt); got != own {
		t.Errorf("git-prompt.sh already holds every line and must stay as it is, got\n%q", got)
	}
}

// Newer Git for Windows keeps its files under ucrt64 instead of mingw64; the icon of the
// created profile is taken from whichever holds it.
func TestTerminalGitBashIconComesFromTheFolderThatHasIt(t *testing.T) {
	for _, dir := range []string{"mingw64", "ucrt64"} {
		t.Run(dir, func(t *testing.T) {
			o, wt := terminalSetup(t, "company")
			o.Terminal = leanCommon()
			writeTest(t, wt, strings.Replace(companyWT, `{ "guid": "{guid-bash}", "name": "Git Bash" },`, "", 1))
			o.ProgramFiles = t.TempDir()
			git := filepath.Join(o.ProgramFiles, "Git")
			writeTest(t, filepath.Join(git, "bin", "bash.exe"), "")
			icon := filepath.Join(git, dir, "share", "git", "git-for-windows.ico")
			writeTest(t, icon, "")
			if err := Apply(o); err != nil {
				t.Fatal(err)
			}
			_, list := wtProfiles(t, wt)
			for _, p := range list {
				if p["name"] == "Git Bash" && p["icon"] != icon {
					t.Errorf("icon = %v, want %s", p["icon"], icon)
				}
			}
		})
	}
}

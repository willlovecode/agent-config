package install

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

const toolsJSON = `[
  {"name": "starship", "winget": "Starship.Starship", "for": "the prompt"},
  {"name": "fzf", "winget": "junegunn.fzf", "for": "Ctrl+R, Ctrl+T and Alt+C"}
]`

// toolsSetup is terminalSetup with the tool list and tool runs allowed. PATH holds only
// dir, so no tool of the real machine is found.
func toolsSetup(t *testing.T, dir string) (Options, *bytes.Buffer) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("winget is Windows only")
	}
	o, _ := terminalSetup(t, "company")
	common := terminalCommon()
	common["tools.json"] = &fstest.MapFile{Data: []byte(toolsJSON)}
	o.Terminal = common
	o.SkipTools = false
	out := &bytes.Buffer{}
	o.Out = out
	t.Setenv("PATH", dir)
	return o, out
}

// fakeWinget writes a stand-in winget into dir that records its arguments in
// dir/args.txt, prints wingetSays and exits with code.
func fakeWinget(t *testing.T, dir string, code int) {
	t.Helper()
	writeTest(t, filepath.Join(dir, "winget.bat"),
		"@echo %*>> \"%~dp0args.txt\"\r\n@echo "+wingetSays+"\r\n@exit /b "+strconv.Itoa(code)+"\r\n")
}

const wingetSays = "No applicable installer found; see logs for more details."

func TestTerminalInstallsMissingToolsForTheUserWithWinget(t *testing.T) {
	dir := t.TempDir()
	o, _ := toolsSetup(t, dir)
	fakeWinget(t, dir, 0)
	// fzf is already installed by winget, in its per-user package folder.
	writeTest(t, filepath.Join(o.LocalAppData, "Microsoft", "WinGet", "Packages",
		"junegunn.fzf_Microsoft.Winget.Source_8wekyb3d8bbwe", "fzf.exe"), "")

	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "args.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var runs []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		runs = append(runs, strings.Join(strings.Fields(l), " "))
	}
	want := "install --id Starship.Starship -e --source winget --scope user --accept-source-agreements --accept-package-agreements --disable-interactivity"
	if len(runs) != 1 || runs[0] != want {
		t.Errorf("winget runs = %q, want only %q", runs, want)
	}
}

func TestTerminalCarriesOnWhenWingetIsMissingOrFails(t *testing.T) {
	for name, withWinget := range map[string]bool{"missing": false, "fails": true} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			o, out := toolsSetup(t, dir)
			if withWinget {
				fakeWinget(t, dir, 1)
			}
			if err := Apply(o); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"Starship.Starship", "junegunn.fzf"} {
				if cmd := "winget install --id " + id + " -e --source winget --scope user"; !strings.Contains(out.String(), cmd) {
					t.Errorf("done screen must name %q:\n%s", cmd, out)
				}
			}
		})
	}
}

func TestTerminalFailedInstallLeavesNoBackupAndSaysWhy(t *testing.T) {
	dir := t.TempDir()
	o, out := toolsSetup(t, dir)
	fakeWinget(t, dir, 1)
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), wingetSays) {
		t.Errorf("done screen must give winget's reason %q:\n%s", wingetSays, out)
	}
	// A rerun changes no file and its installs fail again: nothing was changed, so the
	// backup undo restores must stay the first one.
	out.Reset()
	if err := Apply(o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Nothing changed; no backup kept.") {
		t.Errorf("a failed install must not count as a change:\n%s", out)
	}
}

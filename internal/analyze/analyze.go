package analyze

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/willlovecode/agent-config/internal/scan"
)

// Analysis is what analysis.json holds: facts first, a model's reading added later.
type Analysis struct {
	Version  int       `json:"version"`
	Created  time.Time `json:"created"`
	Roots    []string  `json:"roots"`
	Since    time.Time `json:"since"` // own commits counted from here
	Repos    []Repo    `json:"repos"`
	Tools    []Tool    `json:"tools"`
	Terminal Terminal  `json:"terminal"`
	Reading  *Reading  `json:"reading,omitempty"` // nil until a model has read the facts
}

// MaxAge is how long an analysis pre-fills the wizard; work changes, so it expires.
const MaxAge = 30 * 24 * time.Hour

// Load reads analysis.json.
func Load(path string) (*Analysis, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	a := &Analysis{}
	if err := json.Unmarshal(b, a); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return a, nil
}

type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Note    string `json:"note,omitempty"`
}

type Terminal struct {
	WindowsTerminal *WindowsTerminal `json:"windows_terminal,omitempty"`
	Shells          []string         `json:"shells"` // pwsh, powershell, git_bash, wsl
}

type Options struct {
	Roots []string
	Depth int // folders below a root to look for repos
	Days  int // own commits from this many days back
}

// toolNames are looked up on PATH beyond what the repos already show.
var toolNames = [][]string{
	{"git"}, {"java", "-version"}, {"mvn"}, {"gradle"}, {"node"}, {"npm"}, {"python"}, {"uv"},
	{"go", "version"}, {"dotnet"}, {"docker"}, {"kubectl", "version", "--client"}, {"helm", "version"},
	{"terraform"}, {"az"}, {"aws"}, {"gcloud"}, {"code"}, {"idea64"}, {"copilot"}, {"claude"}, {"codex"},
	{"gemini"}, {"oh-my-posh"}, {"starship"},
}

// Collect gathers the facts. It starts git and the found tools, nothing else.
func Collect(o Options) *Analysis {
	now := time.Now()
	a := &Analysis{Version: 1, Created: now, Roots: o.Roots, Since: now.AddDate(0, 0, -o.Days)}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); a.Repos = repos(o, a.Since) }()
	go func() { defer wg.Done(); a.Tools = tools() }()
	a.Terminal = terminal()
	wg.Wait()
	return a
}

func repos(o Options, since time.Time) []Repo {
	dirs := FindRepos(o.Roots, o.Depth)
	out := make([]Repo, len(dirs))
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, d := range dirs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i] = Inspect(d)
			if c, err := OwnCommits(d, "", since); err == nil {
				out[i].Commits = c
			}
		}()
	}
	wg.Wait()
	return out
}

func tools() []Tool {
	var ps []*scan.Program
	for _, t := range toolNames {
		args := t[1:]
		if len(args) == 0 {
			args = []string{"--version"}
		}
		ps = append(ps, &scan.Program{Name: t[0], Args: args})
	}
	scan.Look(ps)
	out := []Tool{}
	for _, p := range ps {
		if p.Available() {
			out = append(out, Tool{Name: p.Name, Version: p.Version, Note: p.Note})
		}
	}
	return out
}

func terminal() Terminal {
	t := Terminal{Shells: []string{}}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		for _, p := range WindowsTerminalSettings(local) {
			if wt, err := ReadWindowsTerminal(p); err == nil {
				t.WindowsTerminal = wt
				break
			}
		}
	}
	for _, s := range []struct{ name, cmd string }{{"pwsh", "pwsh"}, {"powershell", "powershell"}, {"wsl", "wsl"}} {
		if _, err := exec.LookPath(s.cmd); err == nil {
			t.Shells = append(t.Shells, s.name)
		}
	}
	// Git Bash, not the WSL bash.exe in System32.
	for _, p := range []string{os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA") + `\Programs`} {
		if p == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(p, "Git", "bin", "bash.exe")); err == nil {
			t.Shells = append(t.Shells, "git_bash")
			break
		}
	}
	return t
}

// Path is where analysis.json lives: %APPDATA%\agtk on Windows.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "agtk", "analysis.json"), nil
}

// Save writes the analysis as indented JSON, readable by the user before any model is.
func (a *Analysis) Save(path string) error {
	b, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

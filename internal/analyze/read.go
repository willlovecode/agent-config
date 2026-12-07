package analyze

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// DefaultModel reads the facts; the same model every time, so analyses compare.
const DefaultModel = "claude-sonnet-5.5"

// Reading is the model's interpretation of the facts, in the wizard's own values.
type Reading struct {
	Model      string            `json:"model"`
	Effort     string            `json:"effort"` // Copilot CLI has no documented effort flag yet
	Work       []string          `json:"work"`
	Stacks     []string          `json:"stacks"`
	Frameworks []string          `json:"frameworks"`
	Evidence   map[string]string `json:"evidence"` // value -> one line: why
	Terminal   struct {
		DefaultShell string `json:"default_shell"`
		Notes        string `json:"notes"`
	} `json:"terminal"`
	Packs []string `json:"packs"`
	Rules []string `json:"rules"` // suggestions for the work instructions; applied only when confirmed
}

// Excerpt is the start of one file the model may read, chosen by agtk.
type Excerpt struct {
	Repo, File, Text string
}

type ReadOptions struct {
	Command  string              // copilot, or a stand-in in tests
	Model    string              // DefaultModel unless overridden
	Choices  map[string][]string // question id -> the values the wizard accepts
	Excerpts []Excerpt
}

// ReadWithCopilot asks Copilot CLI, with no tools, to read the facts and excerpts and
// answer in the wizard's values. Values outside Choices are dropped.
func ReadWithCopilot(ctx context.Context, a *Analysis, o ReadOptions) (*Reading, error) {
	if o.Command == "" {
		o.Command = "copilot"
	}
	if o.Model == "" {
		o.Model = DefaultModel
	}
	prompt, err := buildPrompt(a, o)
	if err != nil {
		return nil, err
	}
	answer, err := runCopilot(ctx, o, prompt)
	if err != nil {
		return nil, err
	}
	r, err := parseReading(answer)
	if err != nil {
		// One retry, saying what was wrong. A failed run (such as a missing model) is not retried.
		retry := prompt + "\nYour previous answer was not valid (" + err.Error() + "). Answer with the JSON object only.\n"
		if answer, err = runCopilot(ctx, o, retry); err != nil {
			return nil, err
		}
		if r, err = parseReading(answer); err != nil {
			return nil, err
		}
	}
	r.Model, r.Effort = o.Model, "model default"
	r.Work = keep(r.Work, o.Choices["work"])
	r.Stacks = keep(r.Stacks, o.Choices["stacks"])
	r.Frameworks = keep(r.Frameworks, o.Choices["frameworks"])
	return r, nil
}

// runCopilot runs one prompt through Copilot CLI with no tools, from a neutral folder.
func runCopilot(ctx context.Context, o ReadOptions, prompt string) (string, error) {
	cmd := exec.CommandContext(ctx, o.Command, "--model", o.Model, "--silent", "--available-tools=")
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Dir = os.TempDir()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("copilot --model %s: %v: %s", o.Model, err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// promptRepo is what the model sees of a repo: no local path.
type promptRepo struct {
	Name      string         `json:"name"`
	Languages map[string]int `json:"languages"`
	Build     []string       `json:"build"`
	CI        []string       `json:"ci"`
	Tests     []string       `json:"tests"`
	Commits   *Commits       `json:"your_commits,omitempty"`
}

func buildPrompt(a *Analysis, o ReadOptions) (string, error) {
	repos := make([]promptRepo, len(a.Repos))
	for i, r := range a.Repos {
		repos[i] = promptRepo{r.Name, r.Languages, r.Build, r.CI, r.Tests, r.Commits}
	}
	term := a.Terminal
	if term.WindowsTerminal != nil {
		wt := *term.WindowsTerminal
		wt.Settings = "" // a local path
		term.WindowsTerminal = &wt
	}
	facts, err := json.MarshalIndent(map[string]any{"repos": repos, "tools": a.Tools, "terminal": term}, "", "  ")
	if err != nil {
		return "", err
	}
	choices, _ := json.MarshalIndent(o.Choices, "", "  ")
	var b strings.Builder
	b.WriteString("You classify what kind of software work is done on this machine, so a setup tool can configure coding agents for it.\n" +
		"Use only the facts and file excerpts below. Answer with one JSON object and nothing else:\n" +
		`{"work": [], "stacks": [], "frameworks": [], "evidence": {"<value>": "one line: which repo or fact shows it"},` +
		` "terminal": {"default_shell": "pwsh|powershell|bash|wsl", "notes": ""}, "packs": [], "rules": []}` + "\n" +
		"work, stacks and frameworks may only use these values:\n")
	b.Write(choices)
	b.WriteString("\nrules: at most five short rules worth adding to the agents' instructions for this work, or none.\n" +
		"Weigh the user's own commits more than repo contents; a repo they never commit to says little.\n\nFacts:\n")
	b.Write(facts)
	for _, e := range o.Excerpts {
		fmt.Fprintf(&b, "\n\n--- %s/%s (start of file) ---\n%s", e.Repo, e.File, e.Text)
	}
	b.WriteString("\n")
	return b.String(), nil
}

// parseReading takes the first JSON object in the answer, fenced or not.
func parseReading(answer string) (*Reading, error) {
	start, end := strings.Index(answer, "{"), strings.LastIndex(answer, "}")
	if start < 0 || end < start {
		return nil, fmt.Errorf("the answer holds no JSON object")
	}
	r := &Reading{}
	if err := json.Unmarshal([]byte(answer[start:end+1]), r); err != nil {
		return nil, fmt.Errorf("the answer is not the expected JSON: %w", err)
	}
	return r, nil
}

func keep(values, allowed []string) []string {
	out := []string{}
	for _, v := range values {
		if slices.Contains(allowed, v) && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

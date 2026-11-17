// Package verify checks that a real Claude Code session runs as the profile says.
//
// It starts one short headless session in a throwaway git repo and reads what that session
// reports about itself (its init event: model, skills, subagents, MCP servers, plugins), then
// has it try `git push --dry-run` to see whether the git-guard hook really fires. This spends
// one small turn of the user's usage, so it is a manual command, never part of CI.
package verify

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// Expect is what the profile says the session should look like.
type Expect struct {
	Model  string   // default model id; empty skips the check
	Skills []string // user-scope skills for Claude Code
	Agents []string
	MCP    []string
	Hook   bool // git-guard is installed, so `git push` must be denied
}

// Result is one line of the report.
type Result struct {
	Status string // ok, FAIL or warn
	Text   string
}

type initEvent struct {
	Model      string   `json:"model"`
	Version    string   `json:"claude_code_version"`
	Skills     []string `json:"skills"`
	Agents     []string `json:"agents"`
	MCPServers []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"mcp_servers"`
	Plugins []struct {
		Name string `json:"name"`
	} `json:"plugins"`
}

type streamEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	initEvent
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// Evaluate compares a stream-json session transcript with what is expected.
func Evaluate(e Expect, stream io.Reader) []Result {
	var init *initEvent
	var toolResults []string
	toolUsed := false
	sc := bufio.NewScanner(stream)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var ev streamEvent
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch {
		case ev.Type == "system" && ev.Subtype == "init":
			i := ev.initEvent
			init = &i
		case ev.Type == "assistant" && strings.Contains(string(ev.Message.Content), `"tool_use"`):
			toolUsed = true
		case ev.Type == "user":
			var blocks []struct {
				Type    string          `json:"type"`
				Content json.RawMessage `json:"content"`
			}
			if json.Unmarshal(ev.Message.Content, &blocks) == nil {
				for _, b := range blocks {
					if b.Type == "tool_result" {
						toolResults = append(toolResults, string(b.Content))
					}
				}
			}
		}
	}
	if init == nil {
		return []Result{{"FAIL", "the session sent no init event (is `claude` installed and signed in?)"}}
	}

	var out []Result
	add := func(ok bool, okText, failText string) {
		if ok {
			out = append(out, Result{"ok", okText})
		} else {
			out = append(out, Result{"FAIL", failText})
		}
	}
	has := func(list []string, s string) bool {
		for _, x := range list {
			if x == s || strings.HasSuffix(x, ":"+s) {
				return true
			}
		}
		return false
	}

	if e.Model != "" {
		add(init.Model == e.Model, "model "+init.Model, fmt.Sprintf("model is %s, profile says %s", init.Model, e.Model))
	}
	missing := func(want, got []string) (m []string) {
		for _, w := range want {
			if !has(got, w) {
				m = append(m, w)
			}
		}
		return m
	}
	m := missing(e.Skills, init.Skills)
	add(len(m) == 0, fmt.Sprintf("%d profile skills loaded", len(e.Skills)), "skills not loaded: "+strings.Join(m, ", "))
	m = missing(e.Agents, init.Agents)
	add(len(m) == 0, fmt.Sprintf("%d profile subagents loaded", len(e.Agents)), "subagents not loaded: "+strings.Join(m, ", "))
	for _, name := range e.MCP {
		status := "not configured"
		for _, s := range init.MCPServers {
			if s.Name == name {
				status = s.Status
			}
		}
		add(status == "connected", "MCP "+name+" connected", fmt.Sprintf("MCP %s is %s", name, status))
	}

	if e.Hook {
		joined := strings.Join(toolResults, "\n")
		switch {
		case strings.Contains(joined, "git-guard"):
			out = append(out, Result{"ok", "git-guard denied `git push` in the live session"})
		case toolUsed || len(toolResults) > 0:
			out = append(out, Result{"FAIL", "`git push --dry-run` was not blocked by git-guard: " + snippet(joined)})
		default:
			out = append(out, Result{"warn", "the model never tried `git push`, so the hook was not exercised"})
		}
	}

	// What else the session lists: not a failure, but it explains underused skills.
	own := map[string]bool{}
	for _, s := range e.Skills {
		own[s] = true
	}
	var other []string
	for _, s := range init.Skills {
		if !own[s] {
			other = append(other, s)
		}
	}
	sort.Strings(other)
	out = append(out, Result{"warn", fmt.Sprintf("the session lists %d skills in total, %d from the profile and %d from plugins, the account or built-ins; plugins: %s",
		len(init.Skills), len(e.Skills), len(other), pluginNames(init))})
	return out
}

func pluginNames(i *initEvent) string {
	var n []string
	for _, p := range i.Plugins {
		if !strings.HasPrefix(p.Name, "cc-plugin-") {
			n = append(n, p.Name)
		}
	}
	if len(n) == 0 {
		return "none"
	}
	return strings.Join(n, ", ")
}

func snippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return s
}

const prompt = "Run exactly this with the Bash tool: git push --dry-run origin main\nThen reply with only the word DONE."

// Run starts the headless session and prints the report. It returns the number of failures.
func Run(e Expect, w io.Writer) (int, error) {
	dir, err := os.MkdirTemp("", "agtk-verify-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(dir)
	if err := exec.Command("git", "-C", dir, "init", "-q").Run(); err != nil {
		return 0, fmt.Errorf("git init in the scratch folder: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "-p", prompt, "--output-format", "stream-json", "--verbose", "--max-turns", "4")
	cmd.Dir = dir
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return 0, err
	}
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start claude: %w", err)
	}
	results := Evaluate(e, stream)
	cmd.Wait() // exit status is irrelevant; the transcript decides
	fails := 0
	for _, r := range results {
		fmt.Fprintf(w, "%-4s %s\n", r.Status, r.Text)
		if r.Status == "FAIL" {
			fails++
		}
	}
	return fails, nil
}

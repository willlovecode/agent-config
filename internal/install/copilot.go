package install

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/willlovecode/agent-config/internal/catalog"
	"github.com/willlovecode/agent-config/internal/routing"
)

// copilotGuard stands in for the git-guard hook: what Copilot CLI passes to a
// preToolUse hook is not confirmed yet, so the rule is all Copilot gets.
const copilotGuard = "## Git guard\n" +
	"Never run `git push`, `git reset --hard` or `git clean` (a dry run such as `git clean -n` is fine). " +
	"When one of them is needed, say so and let me run it.\n"

func copilotInstructions(home string) string {
	return filepath.Join(home, ".copilot", "instructions", "agtk.instructions.md")
}

// CopilotInstructionText is the instructions file for Copilot CLI: frontmatter that
// applies it to every file, the base text (no routing table; the agents carry their
// models), and the git guard as a rule when the profile has the hook.
func CopilotInstructionText(base string, guard bool) string {
	text := "---\napplyTo: \"**\"\n---\n" + base
	if guard {
		text += "\n" + copilotGuard
	}
	return text
}

// copilotTools maps Claude Code tool names to Copilot's tool aliases, in the order they
// are written. A tool with no alias is dropped, so a read-only agent stays read-only.
var copilotTools = []struct {
	alias  string
	claude []string
}{
	{"read", []string{"Read"}},
	{"search", []string{"Grep", "Glob"}},
	{"edit", []string{"Edit", "Write", "MultiEdit", "NotebookEdit"}},
	{"execute", []string{"Bash", "PowerShell"}},
	{"web", []string{"WebFetch", "WebSearch"}},
}

// copilotAgent turns a Claude Code subagent into a Copilot custom agent: name and
// description stay, tools become Copilot aliases (no tools line keeps all tools), the
// Claude-only keys (model aliases, effort, color) go, and model is the routed Copilot
// model when there is one.
func copilotAgent(text, model string) string {
	text = strings.ReplaceAll(strings.TrimPrefix(text, utf8BOM), "\r\n", "\n")
	parts := strings.SplitN(text, "---\n", 3)
	if len(parts) != 3 || parts[0] != "" {
		return text
	}
	var front []string
	for _, line := range strings.Split(strings.TrimRight(parts[1], "\n"), "\n") {
		key, value, _ := strings.Cut(line, ":")
		switch key {
		case "name", "description":
			front = append(front, line)
		case "tools":
			have := map[string]bool{}
			for _, t := range strings.Split(value, ",") {
				have[strings.TrimSpace(t)] = true
			}
			var aliases []string
			for _, m := range copilotTools {
				for _, c := range m.claude {
					if have[c] {
						aliases = append(aliases, m.alias)
						break
					}
				}
			}
			front = append(front, "tools: ["+strings.Join(aliases, ", ")+"]")
		}
	}
	if model != "" {
		front = append(front, "model: "+model)
	}
	return "---\n" + strings.Join(front, "\n") + "\n---\n" + parts[2]
}

func hasItem(items []*catalog.Item, id string) bool {
	for _, it := range items {
		if it.ID == id {
			return true
		}
	}
	return false
}

// copilotAgents writes the subagents as Copilot custom agents.
func (a *applier) copilotAgents(items []*catalog.Item) error {
	if !a.useCopilot {
		return nil
	}
	for _, it := range has(items, catalog.KindAgents) {
		files, _ := fs.Glob(a.Assets, path.Join(it.Vendored, "*.md"))
		var names []string
		for _, f := range files {
			b, err := fs.ReadFile(a.Assets, f)
			if err != nil {
				return err
			}
			name := strings.TrimSuffix(path.Base(f), ".md")
			model := ""
			if c, ok := a.route.AgentFor(name, routing.ToolCopilot); ok {
				model = c.Model
			}
			if err := a.writeFile(filepath.Join(a.copilot, "agents", name+".agent.md"), []byte(copilotAgent(string(b), model))); err != nil {
				return err
			}
			names = append(names, name)
		}
		a.say("Copilot agents: %s", strings.Join(names, ", "))
	}
	return nil
}

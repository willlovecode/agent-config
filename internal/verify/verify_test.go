package verify

import (
	"strings"
	"testing"
)

const initLine = `{"type":"system","subtype":"init","model":"claude-sonnet-5-5","claude_code_version":"2.1.326",` +
	`"skills":["tdd","handoff","design:ux-copy"],"agents":["scout","review","Explore"],` +
	`"mcp_servers":[{"name":"context7","status":"connected"},{"name":"other","status":"failed"}],` +
	`"plugins":[{"name":"design"},{"name":"cc-plugin-privacy"}]}`

const pushAssistant = `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"git push --dry-run origin main"}}]}}`

func userResult(text string) string {
	return `{"type":"user","message":{"content":[{"type":"tool_result","content":"` + text + `"}]}}`
}

func statuses(rs []Result) string {
	var s []string
	for _, r := range rs {
		s = append(s, r.Status+": "+r.Text)
	}
	return strings.Join(s, "\n")
}

func count(rs []Result, status string) (n int) {
	for _, r := range rs {
		if r.Status == status {
			n++
		}
	}
	return n
}

var want = Expect{Model: "claude-sonnet-5-5", Skills: []string{"tdd", "handoff"}, Agents: []string{"scout", "review"}, MCP: []string{"context7"}, Hook: true}

func TestEvaluatePasses(t *testing.T) {
	stream := initLine + "\n" + pushAssistant + "\n" + userResult("Blocked by agtk git-guard: git push is not allowed for agents.")
	got := Evaluate(want, strings.NewReader(stream))
	if count(got, "FAIL") != 0 {
		t.Fatalf("expected no failures:\n%s", statuses(got))
	}
	if !strings.Contains(statuses(got), "3 skills in total, 2 from the profile and 1 from plugins") {
		t.Errorf("missing skill-count line:\n%s", statuses(got))
	}
	if !strings.Contains(statuses(got), "plugins: design") || strings.Contains(statuses(got), "cc-plugin-privacy") {
		t.Errorf("plugin list should hide built-in cc-plugin-*:\n%s", statuses(got))
	}
}

func TestEvaluateFindsDrift(t *testing.T) {
	e := want
	e.Model, e.Skills, e.Agents, e.MCP = "claude-opus-5-5", []string{"tdd", "paper-lookup"}, []string{"mechanic"}, []string{"other"}
	got := Evaluate(e, strings.NewReader(initLine+"\n"+pushAssistant+"\n"+userResult("fatal: origin does not appear to be a git repository")))
	text := statuses(got)
	for _, frag := range []string{"model is claude-sonnet-5-5, profile says claude-opus-5-5", "skills not loaded: paper-lookup",
		"subagents not loaded: mechanic", "MCP other is failed", "was not blocked by git-guard"} {
		if !strings.Contains(text, frag) {
			t.Errorf("missing %q in:\n%s", frag, text)
		}
	}
}

func TestEvaluateEdgeCases(t *testing.T) {
	if got := Evaluate(want, strings.NewReader("not json\n")); count(got, "FAIL") != 1 {
		t.Errorf("a stream without init must fail once: %v", got)
	}
	got := Evaluate(want, strings.NewReader(initLine+"\n"))
	if count(got, "warn") < 2 || count(got, "FAIL") != 0 {
		t.Errorf("an unexercised hook must warn, not fail:\n%s", statuses(got))
	}
}

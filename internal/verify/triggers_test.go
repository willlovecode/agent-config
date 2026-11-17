package verify

import (
	"strings"
	"testing"
)

const skillCall = `{"type":"assistant","message":{"content":[{"type":"text","text":"x"},{"type":"tool_use","name":"Skill","input":{"skill":"tdd"}},{"type":"tool_use","name":"Bash","input":{"command":"ls"}}]}}`

func TestSkillCalls(t *testing.T) {
	got, tools := SkillCalls(strings.NewReader("junk\n" + skillCall + "\n" + initLine + "\n"))
	if len(got) != 1 || got[0] != "tdd" || len(tools) != 1 || tools[0] != "Bash" {
		t.Fatalf("got %v and tools %v, want [tdd] and [Bash]", got, tools)
	}
}

func TestJudge(t *testing.T) {
	profile := []string{"tdd", "diagnosing-bugs"}
	cases := []struct {
		want  string
		calls []string
		ok    bool
	}{
		{"tdd", []string{"tdd"}, true},
		{"tdd", nil, false},
		{"tdd", []string{"diagnosing-bugs"}, false},
		{"", nil, true},
		{"", []string{"design:ux-copy"}, true}, // a skill outside the profile is ignored
		{"", []string{"tdd"}, false},
	}
	for _, c := range cases {
		if got := Judge(TriggerCase{Want: c.want}, profile, c.calls); got != c.ok {
			t.Errorf("Judge(want %q, calls %v) = %v, want %v", c.want, c.calls, got, c.ok)
		}
	}
}

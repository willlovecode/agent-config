// Package check holds the repo checks CI runs through `agtk check`: catalog and skill
// validation, agreement with the PowerShell installer's files, and the context budget.
package check

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/willlovecode/agent-config/internal/catalog"
	"github.com/willlovecode/agent-config/internal/install"
	"github.com/willlovecode/agent-config/internal/profile"
	"github.com/willlovecode/agent-config/internal/routing"
)

type checker struct {
	w        io.Writer
	failures int
}

func (c *checker) fail(format string, a ...any) {
	c.failures++
	fmt.Fprintf(c.w, "FAIL "+format+"\n", a...)
}

// Run checks the repo at root and returns the number of failures.
func Run(root string, w io.Writer) int {
	c := &checker{w: w}
	fsys := os.DirFS(root)
	cat, err := catalog.Load(fsys)
	if err != nil {
		c.fail("catalog: %v", err)
		return c.failures
	}
	fmt.Fprintf(w, "catalog: %d items\n", len(cat.Items))
	c.skills(fsys, cat)
	c.baseline(fsys, cat)
	dirs, _ := filepath.Glob(filepath.Join(root, "profiles", "*", "profile.yaml"))
	for _, d := range dirs {
		c.profile(fsys, cat, filepath.Dir(d))
	}
	return c.failures
}

func (c *checker) skills(fsys fs.FS, cat *catalog.Catalog) {
	for _, it := range cat.Items {
		if it.Kind != catalog.KindSkill {
			continue
		}
		b, _ := fs.ReadFile(fsys, path.Join(it.Vendored, "SKILL.md"))
		name, desc := catalog.Frontmatter(b)
		if name != it.ID {
			c.fail("%s: frontmatter name is %q", it.ID, name)
		}
		if desc == "" || len(desc) > 1024 {
			c.fail("%s: description must be 1-1024 chars (has %d)", it.ID, len(desc))
		}
	}
}

type baselineSkill struct {
	Name         string   `json:"name"`
	Pack         string   `json:"pack"`
	Scope        string   `json:"scope"`
	Repo         string   `json:"repo"`
	Path         string   `json:"path"`
	Commit       string   `json:"commit"`
	Tools        []string `json:"tools"`
	ExplicitOnly bool     `json:"explicit_only"`
}

func readBaseline(fsys fs.FS) ([]baselineSkill, error) {
	b, err := fs.ReadFile(fsys, "skills/baseline.json")
	if err != nil {
		return nil, err
	}
	var bl struct{ Skills []baselineSkill }
	return bl.Skills, json.Unmarshal(b, &bl)
}

// baseline checks that skills/baseline.json (read by the PowerShell installer) and the
// catalog describe the same skills at the same pins.
func (c *checker) baseline(fsys fs.FS, cat *catalog.Catalog) {
	skills, err := readBaseline(fsys)
	if err != nil {
		c.fail("skills/baseline.json: %v", err)
		return
	}
	seen := map[string]bool{}
	for _, s := range skills {
		seen[s.Name] = true
		it, ok := cat.Get(s.Name)
		if !ok || it.Kind != catalog.KindSkill {
			c.fail("baseline skill %s has no catalog item", s.Name)
			continue
		}
		scope := s.Scope
		if scope == "" {
			scope = "user"
		}
		var tools []string
		for _, t := range s.Tools {
			tools = append(tools, strings.Replace(t, "claude", "claude_code", 1))
		}
		want := fmt.Sprintf("%s %s %s %s %s %v %v", s.Pack, scope, s.Repo, s.Path, s.Commit, s.ExplicitOnly, sorted(tools))
		got := fmt.Sprintf("%s %s %s %s %s %v %v", it.Pack, it.Scope, it.Source.Repo, it.Source.Path, it.Source.Commit, it.ExplicitOnly, sorted(it.Tools))
		if want != got {
			c.fail("%s: baseline.json says %q, catalog says %q", s.Name, want, got)
		}
	}
	for _, it := range cat.Items {
		if it.Kind == catalog.KindSkill && !it.Authored && !seen[it.ID] {
			c.fail("catalog skill %s is missing from skills/baseline.json", it.ID)
		}
	}
	fmt.Fprintf(c.w, "baseline.json: %d skills agree with the catalog\n", len(skills))
}

type legacyProfile struct {
	Packs         []string `json:"packs"`
	ProjectSkills []struct {
		Project string   `json:"project"`
		Skills  []string `json:"skills"`
	} `json:"projectSkills"`
	MCP []struct {
		Name string `json:"name"`
	} `json:"mcp"`
	NPMGlobal     []string `json:"npmGlobal"`
	ClaudePlugins []struct {
		ID string `json:"id"`
	} `json:"claudePlugins"`
}

func (c *checker) profile(fsys fs.FS, cat *catalog.Catalog, dir string) {
	name := filepath.Base(dir)
	p, err := profile.Load(dir)
	if err != nil {
		c.fail("profile %s: %v", name, err)
		return
	}
	items, err := p.Resolve(cat)
	if err != nil {
		c.fail("profile %s: %v", name, err)
		return
	}
	c.legacy(cat, p, items, name)
	c.budget(fsys, p, items, name)
	c.modelSettings(p, name)
}

// modelSettings fails when a profile that routes models has a model-settings file that
// sets an effort the preset does not: apply lets the file win, which silently undoes the
// preset.
func (c *checker) modelSettings(p *profile.Profile, name string) {
	route, _, err := p.Answers.ResolveRouting()
	if err != nil || route == nil || p.ClaudeModelSettings == "" {
		return // budget reports a bad routing answer
	}
	b, err := p.File(p.ClaudeModelSettings)
	if err != nil {
		c.fail("profile %s: %v", name, err)
		return
	}
	diffs, err := routing.ModelDifferences(route.ClaudeEfforts(), b)
	if err != nil {
		c.fail("profile %s: %s: %v", name, p.ClaudeModelSettings, err)
		return
	}
	for _, d := range diffs {
		c.fail("profile %s: %s sets %s to %s, routing preset %s says %s", name, p.ClaudeModelSettings, d.Model, d.Profile, route.Preset.ID, d.Preset)
	}
}

// legacy compares profile.yaml with the profile.json the PowerShell installer reads.
func (c *checker) legacy(cat *catalog.Catalog, p *profile.Profile, items []*catalog.Item, name string) {
	b, err := p.File("profile.json")
	if err != nil {
		return // no fallback for this profile
	}
	var lp legacyProfile
	if err := json.Unmarshal(b, &lp); err != nil {
		c.fail("profile %s: profile.json: %v", name, err)
		return
	}
	if r := routing.Active(p.Answers.Routing); r != "" {
		fmt.Fprintf(c.w, "note: profile %s routes models (%s); install.ps1 applies that only by handing over to agtk.exe, its legacy path does not\n", name, r)
	}
	var want, got []string
	for _, it := range cat.Items {
		// Authored skills have no pin for baseline.json, so the PowerShell installer never installs them.
		if (it.Kind == catalog.KindSkill || it.Kind == catalog.KindAgents) && !it.Authored && it.Scope == "user" && contains(lp.Packs, it.Pack) {
			want = append(want, it.ID)
		}
	}
	for _, m := range lp.MCP {
		want = append(want, m.Name)
	}
	for _, pl := range lp.ClaudePlugins {
		for _, it := range cat.Items {
			if it.Plugin != nil && it.Plugin.ID == pl.ID {
				want = append(want, it.ID)
			}
		}
	}
	var npm []string
	for _, it := range items {
		switch it.Kind {
		case catalog.KindSkill, catalog.KindAgents, catalog.KindMCP, catalog.KindPlugin:
			if !it.Authored {
				got = append(got, it.ID)
			}
		}
		npm = append(npm, it.NPM...)
	}
	if a, b := sorted(want), sorted(got); fmt.Sprint(a) != fmt.Sprint(b) {
		c.fail("profile %s: profile.json means %v, profile.yaml has %v", name, a, b)
	}
	if a, b := sorted(lp.NPMGlobal), sorted(npm); fmt.Sprint(a) != fmt.Sprint(b) {
		c.fail("profile %s: npm packages differ: profile.json %v, catalog %v", name, a, b)
	}
	var wantProj, gotProj []string
	for _, ps := range lp.ProjectSkills {
		for _, s := range ps.Skills {
			wantProj = append(wantProj, ps.Project+":"+s)
		}
	}
	for _, pi := range p.ProjectItems {
		for _, s := range pi.Items {
			gotProj = append(gotProj, pi.Project+":"+s)
		}
	}
	if a, b := sorted(wantProj), sorted(gotProj); fmt.Sprint(a) != fmt.Sprint(b) {
		c.fail("profile %s: project skills differ: profile.json %v, profile.yaml %v", name, a, b)
	}
}

type budgetRow struct {
	label    string
	val, max int
}

func (c *checker) budget(fsys fs.FS, p *profile.Profile, items []*catalog.Item, name string) {
	skillCount, skillTokens, agentTokens := 0, 0, 0
	lim := p.Limits()
	var texts []string // joined before counting, as the instruction files are
	for _, it := range items {
		cost := catalog.Cost(fsys, it)
		switch it.Kind {
		case catalog.KindInstructions:
			b, _ := fs.ReadFile(fsys, it.Vendored)
			texts = append(texts, string(b))
		case catalog.KindSkill:
			if !it.ExplicitOnly {
				skillCount++
				skillTokens += cost
			}
		case catalog.KindAgents:
			agentTokens += cost
		}
	}
	if p.Instructions != "" {
		b, _ := p.File(p.Instructions)
		texts = append(texts, string(b))
	}
	// The shell rule apply adds; counted even where apply would leave it out for lack of
	// Git for Windows, as the budget is the most the instructions can be.
	term, _ := fs.Sub(fsys, "terminal")
	if rule := install.ShellRule(fsys, p.Answers, term); rule != "" {
		texts = append(texts, rule)
	}
	// Count each tool's generated instructions independently.
	useClaude := len(p.Answers.Tools) == 0 || contains(p.Answers.Tools, "claude_code")
	useCodex := len(p.Answers.Tools) == 0 || contains(p.Answers.Tools, "codex")
	route, _, err := p.Answers.ResolveRouting()
	if err != nil {
		c.fail("profile %s: %v", name, err)
	}
	claudeText, codexText, geminiText := install.SetupInstructionTexts(texts, route)
	var rows []budgetRow
	instructions := 0
	if useClaude {
		n := catalog.Tokens(claudeText)
		rows = append(rows, budgetRow{"instructions (CLAUDE.md)", n, lim.Instructions})
		instructions = n
	}
	if useCodex {
		n := catalog.Tokens(codexText)
		rows = append(rows, budgetRow{"instructions (AGENTS.md)", n, lim.Instructions})
		instructions = max(instructions, n) // a session loads one of the files
	}
	if contains(p.Answers.Tools, "gemini") {
		n := catalog.Tokens(geminiText)
		rows = append(rows, budgetRow{"instructions (GEMINI.md)", n, lim.Instructions})
		instructions = max(instructions, n)
	}
	if contains(p.Answers.Tools, "copilot") {
		guard := false
		for _, it := range items {
			guard = guard || it.ID == "git-guard"
		}
		n := catalog.Tokens(install.CopilotInstructionText(install.BaseInstructionText(texts), guard))
		rows = append(rows, budgetRow{"instructions (Copilot)", n, lim.Instructions})
		instructions = max(instructions, n)
	}
	fmt.Fprintf(c.w, "\n%s\n", name)
	rows = append(rows,
		budgetRow{"listed skills (count)", skillCount, lim.SkillCount},
		budgetRow{"listed skill descriptions", skillTokens, lim.SkillTokens},
		budgetRow{"subagent descriptions", agentTokens, lim.AgentTokens})
	for _, r := range rows {
		mark := "ok  "
		if r.val > r.max {
			mark = "OVER"
			c.failures++
		}
		fmt.Fprintf(c.w, "  %s %-28s %5d / %d\n", mark, r.label, r.val, r.max)
	}
	fmt.Fprintf(c.w, "  total always-loaded ~%d tokens\n", instructions+skillTokens+agentTokens)
}

func sorted(l []string) []string {
	out := append([]string(nil), l...)
	sort.Strings(out)
	return out
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

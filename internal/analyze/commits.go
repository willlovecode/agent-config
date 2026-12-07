package analyze

import (
	"context"
	"fmt"
	"os/exec"
	"path"
	"strings"
	"time"
)

// Commits sums up the user's own recent commits in one repo. Messages are reduced to
// keyword counts; neither messages nor file names are kept.
type Commits struct {
	Count    int            `json:"count"`
	Files    map[string]int `json:"files"`    // changed files by extension
	Folders  map[string]int `json:"folders"`  // changed files by top-level folder
	Keywords map[string]int `json:"keywords"` // commits whose message names the kind of work
}

// keywords maps a word stem in a commit message to the kind of work it names.
var keywords = []struct{ stem, kind string }{
	{"fix", "fix"}, {"bug", "fix"}, {"hotfix", "fix"}, {"migrat", "migrate"}, {"upgrad", "upgrade"},
	{"bump", "upgrade"}, {"test", "test"}, {"refactor", "refactor"}, {"review", "review"},
	{"feat", "feature"}, {"implement", "feature"}, {"doc", "docs"}, {"pipeline", "ci"}, {"ci", "ci"},
	{"perf", "performance"}, {"secur", "security"}, {"cve", "security"},
}

// OwnCommits reads the commits since the given time whose author e-mail is email, or
// the repo's user.email when email is empty. Merges are left out.
func OwnCommits(repo, email string, since time.Time) (*Commits, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if email == "" {
		out, err := exec.CommandContext(ctx, "git", "-C", repo, "config", "user.email").Output()
		if email = strings.TrimSpace(string(out)); err != nil || email == "" {
			return nil, fmt.Errorf("%s: no user.email to find your commits by", repo)
		}
	}
	out, err := exec.CommandContext(ctx, "git", "-C", repo, "log", "--no-merges", "--fixed-strings",
		"--author=<"+email+">", "--since="+since.Format(time.RFC3339), "--name-only", "--format=%x1e%s").Output()
	if err != nil {
		return nil, fmt.Errorf("%s: git log: %w", repo, err)
	}
	c := &Commits{Files: map[string]int{}, Folders: map[string]int{}, Keywords: map[string]int{}}
	for _, rec := range strings.Split(string(out), "\x1e") {
		lines := strings.Split(strings.TrimSpace(rec), "\n")
		if lines[0] == "" {
			continue
		}
		c.Count++
		kinds := map[string]bool{}
		for _, word := range strings.FieldsFunc(strings.ToLower(lines[0]), func(r rune) bool {
			return !(r >= 'a' && r <= 'z')
		}) {
			for _, k := range keywords {
				if strings.HasPrefix(word, k.stem) && (k.stem != "ci" || word == "ci") {
					kinds[k.kind] = true
				}
			}
		}
		for k := range kinds {
			c.Keywords[k]++
		}
		for _, f := range lines[1:] {
			if f = strings.TrimSpace(f); f == "" {
				continue
			}
			if ext := strings.ToLower(path.Ext(f)); ext != "" {
				c.Files[ext]++
			}
			if i := strings.Index(f, "/"); i > 0 {
				c.Folders[f[:i]]++
			}
		}
	}
	return c, nil
}

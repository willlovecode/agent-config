package analyze

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// commit writes the files and commits them as the given author at the given time.
func commit(t *testing.T, repo, email, msg string, when time.Time, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(repo, filepath.FromSlash(f))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(msg+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	date := when.Format(time.RFC3339)
	env := append(os.Environ(), "GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL="+email, "GIT_AUTHOR_DATE="+date,
		"GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL="+email, "GIT_COMMITTER_DATE="+date)
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "--no-gpg-sign", "-m", msg}} {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

func TestOwnCommitsCountsOnlyTheUsersRecentCommits(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	exec.Command("git", "-C", repo, "config", "user.email", "me@example.test").Run()
	now := time.Now()
	// In date order, as real history is: git log --since stops at the first old commits.
	commit(t, repo, "me@example.test", "Refactor old importer", now.Add(-400*24*time.Hour), "legacy/Importer.java")
	commit(t, repo, "me@example.test", "Fix rounding in trade totals", now.Add(-48*time.Hour), "src/a/Trade.java")
	commit(t, repo, "me@example.test", "Migrate config to env vars", now.Add(-24*time.Hour), "src/a/Config.java", "config/app.yaml")
	commit(t, repo, "other@example.test", "Add docs and fix typo", now.Add(-12*time.Hour), "docs/guide.md")

	c, err := OwnCommits(repo, "", now.Add(-180*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	want := &Commits{
		Count:    2,
		Files:    map[string]int{".java": 2, ".yaml": 1},
		Folders:  map[string]int{"src": 2, "config": 1},
		Keywords: map[string]int{"fix": 1, "migrate": 1},
	}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("commits = %+v\nwant %+v", c, want)
	}
}

package analyze

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestFindReposStopsAtReposSkipsJunkAndLimitsDepth(t *testing.T) {
	root := tree(t, map[string]string{
		"billing/.git/HEAD":                 "ref: refs/heads/main",
		"billing/libs/vendored/.git/HEAD":   "inside a repo: not listed again",
		"team/pricing/.git/HEAD":            "ref: refs/heads/main",
		"worktree/.git":                     "gitdir: ../billing/.git/worktrees/x", // a worktree's .git is a file
		"node_modules/pkg/.git/HEAD":        "skipped folder",
		"deep/one/two/three/four/.git/HEAD": "below the depth limit",
		"notes/readme.md":                   "no repo",
	})
	got := FindRepos([]string{root, filepath.Join(root, "missing")}, 3)
	want := []string{
		filepath.Join(root, "billing"),
		filepath.Join(root, "team", "pricing"),
		filepath.Join(root, "worktree"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("repos =\n%v\nwant\n%v", got, want)
	}
}

func TestFindReposListsARootThatIsARepo(t *testing.T) {
	root := tree(t, map[string]string{".git/HEAD": "ref: refs/heads/main"})
	if got := FindRepos([]string{root, root}, 3); !reflect.DeepEqual(got, []string{root}) {
		t.Errorf("repos = %v", got)
	}
}

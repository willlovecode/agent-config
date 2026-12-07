package analyze

import (
	"strings"
	"testing"
)

func TestSelectExcerptsTakesOwnReposKnownFilesAndLimits(t *testing.T) {
	rare := tree(t, map[string]string{
		"README.md": strings.Repeat("Pricing engine. ", 20),
		"pom.xml":   "<project>\n<db.password>hunter2</db.password>\n<artifactId>spring-boot</artifactId>\n</project>",
		".env":      "TOKEN=abc",
	})
	busy := tree(t, map[string]string{"package.json": `{"name": "portal"}`})
	never := tree(t, map[string]string{"README.md": "someone else's repo"})
	a := &Analysis{Repos: []Repo{
		{Name: "rare", Path: rare, Commits: &Commits{Count: 5}},
		{Name: "busy", Path: busy, Commits: &Commits{Count: 20}},
		{Name: "never", Path: never, Commits: &Commits{Count: 0}},
	}}

	got := SelectExcerpts(a, 2, 120, 10000)
	var names []string
	for _, e := range got {
		names = append(names, e.Repo+"/"+e.File)
		if len(e.Text) > 120 {
			t.Errorf("%s/%s is %d bytes, over the per-file limit", e.Repo, e.File, len(e.Text))
		}
		if strings.Contains(e.Text, "hunter2") || strings.Contains(e.Text, "TOKEN") {
			t.Errorf("%s/%s carries a secret:\n%s", e.Repo, e.File, e.Text)
		}
	}
	if strings.Join(names, ",") != "busy/package.json,rare/README.md,rare/pom.xml" {
		t.Errorf("excerpts = %v (most own commits first, known files only, none from a repo never committed to)", names)
	}

	if small := SelectExcerpts(a, 2, 120, 60); len(small) != 1 {
		t.Errorf("a 60-byte total allows one excerpt, got %d", len(small))
	}
}

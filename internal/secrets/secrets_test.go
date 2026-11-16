package secrets

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, rel, body string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestScanFindsSecretsWithoutPrintingThem(t *testing.T) {
	dir := t.TempDir()
	key := "sk-" + strings.Repeat("a1B2", 8)
	write(t, dir, "p/.claude/settings.local.json", `{"permissions":{"allow":[
"Bash(PGPASSWORD=hunter2hunter psql -h db.example.com -c select)",
"Bash(curl -H 'Authorization: Bearer abcdefghijklmnop1234' https://x.example.com)",
"Bash(psql postgres://admin:s3cretpass@db.example.com/app)",
"Bash(OPENAI=`+key+` run)",
"Bash(npm run:*)"]}}`)
	var out bytes.Buffer
	got, err := Scan([]string{dir}, &out)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, f := range got {
		kinds[f.Kind] = true
	}
	for _, want := range []string{"assigned secret", "bearer token", "password in URL", "provider key"} {
		if !kinds[want] {
			t.Errorf("missing finding kind %q in %v", want, kinds)
		}
	}
	for _, leak := range []string{"hunter2hunter", "abcdefghijklmnop1234", "s3cretpass", key} {
		if strings.Contains(out.String(), leak) {
			t.Errorf("output leaks a secret value: %q", leak)
		}
	}
}

func TestScanIgnoresPlaceholdersAndOtherFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".claude/settings.json", `{"permissions":{"allow":["Bash(PGPASSWORD=$DB_PASSWORD psql)","Bash(curl -H \"Authorization: Bearer ${TOKEN}\" x)","Bash(npm run:*)"]}}`)
	write(t, dir, "src/notes.json", `{"password":"realvaluehere"}`) // not an agent settings file
	write(t, dir, "node_modules/x/.claude/settings.json", `{"password":"realvaluehere"}`)
	var out bytes.Buffer
	got, _ := Scan([]string{dir}, &out)
	if len(got) != 0 {
		t.Fatalf("expected no findings, got %v\n%s", got, out.String())
	}
	if !strings.Contains(out.String(), "1 agent settings file(s) scanned, 0 finding(s)") {
		t.Errorf("unexpected summary:\n%s", out.String())
	}
}

func TestScanReportsGitState(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	p := write(t, dir, ".claude/settings.local.json", `{"permissions":{"allow":["Bash(mysql -u root -pSuperSecret1 db)"]}}`)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-f", p}} {
		if err := exec.Command("git", append([]string{"-C", dir}, args...)...).Run(); err != nil {
			t.Skipf("git %v: %v", args, err)
		}
	}
	var out bytes.Buffer
	got, _ := Scan([]string{dir}, &out)
	if len(got) == 0 || !got[0].Tracked {
		t.Fatalf("expected a tracked finding, got %v\n%s", got, out.String())
	}
	if !strings.Contains(out.String(), "TRACKED by git") || strings.Contains(out.String(), "SuperSecret1") {
		t.Errorf("bad output:\n%s", out.String())
	}
}

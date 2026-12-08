package terminal

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/willlovecode/agent-config/internal/analyze"
)

type Options struct {
	Home       string
	Documents  string // defaults to Home\Documents
	WTSettings string // Windows Terminal's settings.json, "" when there is none
	Out        string
	HomeOut    string // where the home parts go; "" puts them next to the common part in Out
	Filter     *Filter
}

type Report struct {
	Files     []string // written, relative to Out with forward slashes, sorted
	HomeFiles []string // written, relative to HomeOut; empty without HomeOut
	Notes     []Note
}

var (
	psEditions = []string{"WindowsPowerShell", "PowerShell"} // 5.1, 7
	psProfiles = []string{"Microsoft.PowerShell_profile.ps1", "profile.ps1"}
)

// bashFiles maps each captured Bash-style file, relative to the home folder, to where
// capture writes it: the shell's own files, then the lean Git Bash start, the prompt
// Git for Windows loads instead of its own, and starship's config for it.
var bashFiles = []struct{ src, rel string }{
	{".bashrc", "bash/.bashrc"},
	{".bash_profile", "bash/.bash_profile"},
	{".inputrc", "bash/.inputrc"},
	{".config/bash/lean.bashrc", "bash/lean.bashrc"},
	{".config/git/git-prompt.sh", "bash/git-prompt.sh"},
	{".config/starship/bash.toml", "starship/bash.toml"},
}

// LoadMarker starts the lines apply adds to a machine's own file to load the agtk copy.
const LoadMarker = "# added by agtk: loads the shared terminal setup"

// fontSources says where a font can be downloaded, by a part of its name.
var fontSources = []struct{ part, source string }{
	{"MesloLGS NF", "https://github.com/romkatv/powerlevel10k-media"},
	{"Nerd Font", "https://github.com/ryanoasis/nerd-fonts"},
	{"Cascadia", "https://github.com/microsoft/cascadia-code"},
}

// Capture reads the terminal setup under o.Home and writes the common part to o.Out,
// each home part next to it with a .home suffix.
func Capture(o Options) (*Report, error) {
	if o.Documents == "" {
		o.Documents = filepath.Join(o.Home, "Documents")
	}
	files := map[string]string{}
	r := &Report{}
	put := func(rel, common, home string, notes []Note) {
		if common != "" {
			files[rel] = common
		}
		if home != "" {
			files[rel+".home"] = home
		}
		r.Notes = append(r.Notes, notes...)
	}

	for _, ed := range psEditions {
		for _, name := range psProfiles {
			text, ok, err := readText(filepath.Join(o.Documents, ed, name))
			if err != nil {
				return nil, err
			}
			if ok {
				rel := "powershell/" + ed + "/" + name
				common, home, notes := SplitScript(rel, withoutLoadLines(text), PowerShell, o.Filter)
				put(rel, common, home, notes)
			}
		}
	}
	for _, f := range bashFiles {
		text, ok, err := readText(filepath.Join(o.Home, filepath.FromSlash(f.src)))
		if err != nil {
			return nil, err
		}
		if ok {
			common, home, notes := SplitScript(f.rel, withoutLoadLines(text), Bash, o.Filter)
			put(f.rel, common, home, notes)
		}
	}
	if text, ok, err := readText(filepath.Join(o.Home, ".gitconfig")); err != nil {
		return nil, err
	} else if ok {
		common, home, notes := CaptureGitConfig("git/.gitconfig", withoutLoadLines(text), o.Filter)
		put("git/.gitconfig", common, home, notes)
	}
	if err := captureWT(o, files, r); err != nil {
		return nil, err
	}

	separate := o.HomeOut != "" && filepath.Clean(o.HomeOut) != filepath.Clean(o.Out)
	dir := func(rel string) string {
		if separate && isHome(rel) {
			return o.HomeOut
		}
		return o.Out
	}
	for _, rel := range outputs() { // left by an earlier capture, now empty, gone or moved
		var stale []string
		if _, ok := files[rel]; !ok {
			stale = append(stale, filepath.Join(dir(rel), filepath.FromSlash(rel)))
		}
		if separate && isHome(rel) { // the common folder never keeps a home part
			stale = append(stale, filepath.Join(o.Out, filepath.FromSlash(rel)))
		}
		for _, path := range stale {
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
	}
	for rel, text := range files {
		path := filepath.Join(dir(rel), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return nil, err
		}
		if dir(rel) == o.Out {
			r.Files = append(r.Files, rel)
		} else {
			r.HomeFiles = append(r.HomeFiles, rel)
		}
	}
	sort.Strings(r.Files)
	sort.Strings(r.HomeFiles)
	return r, nil
}

// withoutLoadLines drops what apply added to a machine's own file: the marker line and
// the lines after it up to the one naming the agtk copy (at most two more, as in
// .gitconfig's [include]), so a recapture never loads the agtk copy from itself.
// A marker without such a line stays, and so does everything after it.
func withoutLoadLines(text string) string {
	lines := strings.SplitAfter(text, "\n")
	var out strings.Builder
	for i := 0; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == LoadMarker {
			if end := loadLineEnd(lines, i); end > 0 {
				i = end
				continue
			}
		}
		out.WriteString(lines[i])
	}
	return out.String()
}

// loadLineEnd is the index of the line naming the agtk copy within the three lines after
// the marker at lines[i], or 0 when there is none.
func loadLineEnd(lines []string, i int) int {
	for j := i + 1; j < len(lines) && j <= i+3; j++ {
		if strings.Contains(strings.ReplaceAll(lines[j], "\\", "/"), ".agtk/terminal/") {
			return j
		}
	}
	return 0
}

func isHome(rel string) bool { return strings.HasSuffix(rel, ".home") || rel == wtHomeFile }

// outputs is every file Capture can write, relative to Out.
func outputs() []string {
	rels := []string{wtFile, wtHomeFile, "fonts.json"}
	for _, rel := range Scripts() {
		rels = append(rels, rel, rel+".home")
	}
	return rels
}

func captureWT(o Options, files map[string]string, r *Report) error {
	if o.WTSettings == "" {
		return nil
	}
	b, err := os.ReadFile(o.WTSettings)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	c, err := CaptureWindowsTerminal(b, o.Filter)
	if err != nil {
		return err
	}
	if c.Look.Font == "" { // set on the default profile rather than on all profiles
		if wt, err := analyze.ReadWindowsTerminal(o.WTSettings); err == nil {
			c.Look.Font = wt.Font
		}
	}
	files[wtFile] = indent(c.Look)
	if len(c.Home.Moved) > 0 || len(c.Home.Defaults) > 0 {
		files[wtHomeFile] = indent(c.Home)
	}
	r.Notes = append(r.Notes, c.Notes...)
	if c.Look.Font != "" {
		source := ""
		for _, s := range fontSources {
			if strings.Contains(c.Look.Font, s.part) {
				source = s.source
				break
			}
		}
		files["fonts.json"] = indent([]map[string]string{{"name": c.Look.Font, "source": source}})
	}
	return nil
}

func indent(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b) + "\n"
}

func readText(path string) (string, bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(b), true, nil
}

// Scripts lists the shell files capture may write, relative to its out folder:
// PowerShell profiles, then the Bash-style files, then the git config.
func Scripts() []string {
	var rels []string
	for _, ed := range psEditions {
		for _, name := range psProfiles {
			rels = append(rels, "powershell/"+ed+"/"+name)
		}
	}
	for _, f := range bashFiles {
		rels = append(rels, f.rel)
	}
	return append(rels, "git/.gitconfig")
}

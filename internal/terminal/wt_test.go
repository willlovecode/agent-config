package terminal

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const home = `C:\Users\someone`

func testFilter() *Filter {
	return NewFilter(home, []string{"Vega\\b"}, "someone@example.test", "Some One")
}

const wtSettings = `// generated
{
    "$schema": "https://aka.ms/terminal-profiles-schema",
    "defaultProfile": "{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}",
    "copyOnSelect": true,
    "theme": "dark",
    "startupActions": "new-tab -d C:\\Users\\someone\\Code",
    "profiles": {
        "defaults": { "font": { "face": "MesloLGS NF", "size": 11 }, "colorScheme": "Vintage" },
        "list": [
            { "guid": "{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}", "name": "Git Bash", "commandline": "C:\\Program Files\\Git\\bin\\bash.exe -li" },
            { "guid": "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}", "name": "Windows PowerShell" }
        ]
    },
    "schemes": [ { "name": "Vintage", "background": "#000000" } ],
    "actions": [
        { "command": "copy", "keys": "ctrl+c" },
        { "command": { "action": "newTab", "commandline": "C:\\Users\\someone\\bin\\vega.exe" }, "keys": "ctrl+shift+v" },
    ]
}`

func TestCaptureWindowsTerminalKeepsTheLookNotTheMachine(t *testing.T) {
	c, err := CaptureWindowsTerminal([]byte(wtSettings), testFilter())
	if err != nil {
		t.Fatal(err)
	}
	if c.Look.DefaultProfileName != "Git Bash" || c.Look.Font != "MesloLGS NF" {
		t.Errorf("default profile %q font %q", c.Look.DefaultProfileName, c.Look.Font)
	}
	var globals []string
	for k := range c.Look.Globals {
		globals = append(globals, k)
	}
	sort.Strings(globals)
	if !reflect.DeepEqual(globals, []string{"copyOnSelect", "theme"}) {
		t.Errorf("globals = %v (no schema, profile list, default GUID or machine paths)", globals)
	}
	if !strings.Contains(string(c.Look.Schemes), "Vintage") || !strings.Contains(string(c.Look.Defaults), "MesloLGS NF") {
		t.Errorf("schemes %s defaults %s", c.Look.Schemes, c.Look.Defaults)
	}
	var actions []json.RawMessage
	json.Unmarshal(c.Look.Actions, &actions)
	if len(actions) != 1 || !strings.Contains(string(actions[0]), "ctrl+c") {
		t.Errorf("actions = %s", c.Look.Actions)
	}
	if moved := c.Home.Moved["actions"]; len(c.Home.Moved) != 1 || len(moved) != 1 || !strings.Contains(string(moved[0]), "vega.exe") {
		t.Errorf("the personal action belongs in the home part: %v", c.Home.Moved)
	}
	var notes []string
	for _, n := range c.Notes {
		notes = append(notes, string(n.Kind)+": "+n.Why)
	}
	sort.Strings(notes)
	if want := []string{"left out: machine-specific: startupActions", "moved to the home part: actions: home folder"}; !reflect.DeepEqual(notes, want) {
		t.Errorf("notes = %q, want %q", notes, want)
	}
	out, _ := json.Marshal(c.Look)
	if strings.Contains(string(out), "someone") || strings.Contains(string(out), "{2ece5bfe") {
		t.Errorf("the common part leaks the machine:\n%s", out)
	}
}

func TestCaptureWindowsTerminalMovesElevateHome(t *testing.T) {
	settings := `{"profiles": {"defaults": {"elevate": true, "opacity": 80}, "list": []}}`
	c, err := CaptureWindowsTerminal([]byte(settings), testFilter())
	if err != nil {
		t.Fatal(err)
	}
	if string(c.Look.Defaults) != `{"opacity":80}` {
		t.Errorf("common defaults = %s; a work machine must not run every tab as admin", c.Look.Defaults)
	}
	if string(c.Home.Defaults["elevate"]) != "true" {
		t.Errorf("home defaults = %v", c.Home.Defaults)
	}
	if len(c.Notes) != 1 || c.Notes[0].Kind != Moved || !strings.Contains(c.Notes[0].Why, "elevate") {
		t.Errorf("notes = %+v", c.Notes)
	}
}

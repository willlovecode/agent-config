package terminal

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/willlovecode/agent-config/internal/analyze"
)

// WTLook is the part of Windows Terminal's settings that makes it look and behave the
// same on another machine. It is agtk's own format; apply merges it into settings.json.
type WTLook struct {
	DefaultProfileName string                     `json:"default_profile_name,omitempty"`
	Font               string                     `json:"font,omitempty"`
	Defaults           json.RawMessage            `json:"defaults,omitempty"` // profiles.defaults
	Schemes            json.RawMessage            `json:"schemes,omitempty"`
	Themes             json.RawMessage            `json:"themes,omitempty"`
	Actions            json.RawMessage            `json:"actions,omitempty"`
	Keybindings        json.RawMessage            `json:"keybindings,omitempty"` // older name for actions
	Globals            map[string]json.RawMessage `json:"globals,omitempty"`
}

// WTHome is the home part of Windows Terminal's settings, for private devices only.
type WTHome struct {
	Defaults map[string]json.RawMessage   `json:"defaults,omitempty"` // keys taken out of profiles.defaults
	Moved    map[string][]json.RawMessage `json:"moved,omitempty"`    // personal values, by where they came from
}

// homeDefaults are profiles.defaults keys that a work machine must not get.
var homeDefaults = map[string]string{"elevate": "runs every tab as admin"}

type WTCapture struct {
	Look  WTLook
	Home  WTHome
	Notes []Note
}

// notGlobal are top-level keys that are not look: the profile list, its GUIDs, and
// settings that name this machine's folders, profiles or screen.
var notGlobal = map[string]bool{
	"$schema": true, "$help": true, "profiles": true, "defaultProfile": true, "schemes": true, "themes": true,
	"actions": true, "keybindings": true, "startupActions": true, "newTabMenu": true, "initialPosition": true,
}

const (
	wtFile     = "windows-terminal.json"
	wtHomeFile = "windows-terminal.home.json"
)

// CaptureWindowsTerminal reads settings.json (comments and trailing commas allowed).
func CaptureWindowsTerminal(settings []byte, f *Filter) (*WTCapture, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(analyze.StripJSONC(settings), &top); err != nil {
		return nil, fmt.Errorf("Windows Terminal settings: %w", err)
	}
	c := &WTCapture{Look: WTLook{Globals: map[string]json.RawMessage{}}}
	var profiles struct {
		Defaults json.RawMessage `json:"defaults"`
		List     []struct {
			GUID string `json:"guid"`
			Name string `json:"name"`
		} `json:"list"`
	}
	json.Unmarshal(top["profiles"], &profiles)
	var defaultID string
	json.Unmarshal(top["defaultProfile"], &defaultID)
	for _, p := range profiles.List {
		if strings.EqualFold(p.GUID, defaultID) || p.Name == defaultID {
			c.Look.DefaultProfileName = p.Name
		}
	}
	c.Look.Defaults = c.keep(c.takeHomeDefaults(profiles.Defaults), "profiles.defaults", f)
	var defaults struct {
		Font struct{ Face string } `json:"font"`
	}
	json.Unmarshal(profiles.Defaults, &defaults)
	c.Look.Font = defaults.Font.Face
	c.Look.Schemes = c.keep(top["schemes"], "schemes", f)
	c.Look.Themes = c.keep(top["themes"], "themes", f)
	c.Look.Actions = c.actions(top["actions"], "actions", f)
	c.Look.Keybindings = c.actions(top["keybindings"], "keybindings", f)
	for k, v := range top {
		if notGlobal[k] {
			continue
		}
		if kept := c.keep(v, k, f); kept != nil {
			c.Look.Globals[k] = kept
		}
	}
	for k := range top {
		if k == "startupActions" || k == "newTabMenu" || k == "initialPosition" {
			c.Notes = append(c.Notes, Note{File: wtFile, Kind: Omitted, Why: k})
		}
	}
	return c, nil
}

// keep returns v unless it is personal (then noted and left out of the common part).
func (c *WTCapture) keep(v json.RawMessage, where string, f *Filter) json.RawMessage {
	if len(v) == 0 {
		return nil
	}
	if f.Secret(string(v)) {
		c.Notes = append(c.Notes, Note{File: wtFile, Kind: Dropped, Why: where})
		return nil
	}
	if why := f.Personal(string(v)); why != "" {
		c.Notes = append(c.Notes, Note{File: wtFile, Kind: Moved, Why: where + ": " + why})
		if c.Home.Moved == nil {
			c.Home.Moved = map[string][]json.RawMessage{}
		}
		c.Home.Moved[where] = append(c.Home.Moved[where], v)
		return nil
	}
	return v
}

// actions keeps the common actions one by one; personal ones go to the home part.
func (c *WTCapture) actions(v json.RawMessage, where string, f *Filter) json.RawMessage {
	var list []json.RawMessage
	if len(v) == 0 || json.Unmarshal(v, &list) != nil {
		return nil
	}
	var kept []json.RawMessage
	for _, a := range list {
		if k := c.keep(a, where, f); k != nil {
			kept = append(kept, k)
		}
	}
	if kept == nil {
		return nil
	}
	b, _ := json.Marshal(kept)
	return b
}

// takeHomeDefaults moves the homeDefaults keys out of profiles.defaults into the home part.
func (c *WTCapture) takeHomeDefaults(v json.RawMessage) json.RawMessage {
	var defaults map[string]json.RawMessage
	if len(v) == 0 || json.Unmarshal(v, &defaults) != nil {
		return v
	}
	taken := false
	for key, why := range homeDefaults {
		if val, ok := defaults[key]; ok {
			if c.Home.Defaults == nil {
				c.Home.Defaults = map[string]json.RawMessage{}
			}
			c.Home.Defaults[key] = val
			delete(defaults, key)
			c.Notes = append(c.Notes, Note{File: wtFile, Kind: Moved, Why: "profiles.defaults." + key + ": " + why})
			taken = true
		}
	}
	if !taken {
		return v
	}
	b, _ := json.Marshal(defaults)
	return b
}

package analyze

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WindowsTerminal is the look of the terminal's default profile.
type WindowsTerminal struct {
	Settings       string   `json:"settings"` // the settings.json read
	DefaultProfile string   `json:"default_profile"`
	Font           string   `json:"font,omitempty"`
	ColorScheme    string   `json:"color_scheme,omitempty"`
	Profiles       []string `json:"profiles"` // visible profiles, in menu order
}

// WindowsTerminalSettings lists where the stable, preview and unpackaged builds keep
// settings.json, under %LOCALAPPDATA%.
func WindowsTerminalSettings(localAppData string) []string {
	return []string{
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Microsoft", "Windows Terminal", "settings.json"),
	}
}

type wtLook struct {
	Font        struct{ Face string } `json:"font"`
	FontFace    string                `json:"fontFace"` // before font.face
	ColorScheme json.RawMessage       `json:"colorScheme"`
}

func (l wtLook) font() string {
	if l.Font.Face != "" {
		return l.Font.Face
	}
	return l.FontFace
}

// scheme reads colorScheme, which is a name or, with light and dark themes, {"dark": name, ...}.
func (l wtLook) scheme() string {
	var name string
	if json.Unmarshal(l.ColorScheme, &name) == nil {
		return name
	}
	var pair struct{ Dark, Light string }
	if json.Unmarshal(l.ColorScheme, &pair) == nil {
		return pair.Dark
	}
	return ""
}

// ReadWindowsTerminal reads a Windows Terminal settings.json, which allows comments
// and trailing commas.
func ReadWindowsTerminal(path string) (*WindowsTerminal, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s struct {
		DefaultProfile string `json:"defaultProfile"`
		Profiles       struct {
			Defaults wtLook `json:"defaults"`
			List     []struct {
				wtLook
				GUID   string `json:"guid"`
				Name   string `json:"name"`
				Hidden bool   `json:"hidden"`
			} `json:"list"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal(StripJSONC(b), &s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	wt := &WindowsTerminal{Settings: path, Profiles: []string{}}
	look := s.Profiles.Defaults
	wt.Font, wt.ColorScheme = look.font(), look.scheme()
	for _, p := range s.Profiles.List {
		if !p.Hidden {
			wt.Profiles = append(wt.Profiles, p.Name)
		}
		if strings.EqualFold(p.GUID, s.DefaultProfile) || p.Name == s.DefaultProfile {
			wt.DefaultProfile = p.Name
			if f := p.font(); f != "" {
				wt.Font = f
			}
			if c := p.scheme(); c != "" {
				wt.ColorScheme = c
			}
		}
	}
	return wt, nil
}

// StripJSONC removes // and /* */ comments and trailing commas outside strings, so
// encoding/json can read the result.
func StripJSONC(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	out := make([]byte, 0, len(b))
	inString := false
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case inString:
			out = append(out, c)
			if c == '\\' && i+1 < len(b) {
				i++
				out = append(out, b[i])
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(b) && b[i+1] == '/':
			for i < len(b) && b[i] != '\n' {
				i++
			}
			i-- // keep the newline
		case c == '/' && i+1 < len(b) && b[i+1] == '*':
			end := bytes.Index(b[i+2:], []byte("*/"))
			if end < 0 {
				return out
			}
			i += end + 3
		case c == '}' || c == ']':
			// Drop a comma that only whitespace separates from the closing bracket.
			j := len(out) - 1
			for j >= 0 && (out[j] == ' ' || out[j] == '\t' || out[j] == '\r' || out[j] == '\n') {
				j--
			}
			if j >= 0 && out[j] == ',' {
				out = append(out[:j], out[j+1:]...)
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}

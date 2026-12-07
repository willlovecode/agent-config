package terminal

import (
	"strings"
)

type ShellKind int

const (
	PowerShell ShellKind = iota
	Bash
)

type block struct {
	start int // 1-based line number
	lines []string
}

// SplitScript splits a shell profile into top-level blocks (a function, an if, a
// multi-line command stays whole, with the comment lines right above it). A block
// with personal text goes to home, a block that may hold a secret goes nowhere, the
// rest stays in common, in order.
func SplitScript(name, text string, kind ShellKind, f *Filter) (common, home string, notes []Note) {
	var c, h strings.Builder
	for _, b := range blocks(text, kind) {
		body := strings.Join(b.lines, "\n") + "\n"
		if f.Secret(body) {
			notes = append(notes, Note{File: name, Line: b.start, Kind: Dropped})
			continue
		}
		if why := f.Personal(body); why != "" {
			notes = append(notes, Note{File: name, Line: b.start, Kind: Moved, Why: why})
			h.WriteString(body)
			continue
		}
		c.WriteString(body)
	}
	return endClean(c.String()), endClean(h.String()), notes
}

func blocks(text string, kind ShellKind) []block {
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
	if text == "" {
		return nil
	}
	var out []block
	var cur *block
	var comments []string
	commentStart := 0
	depth := 0
	flushComments := func() {
		if len(comments) > 0 {
			out = append(out, block{commentStart, comments})
			comments = nil
		}
	}
	for i, line := range lines {
		n := i + 1
		trimmed := strings.TrimSpace(line)
		if cur == nil {
			switch {
			case trimmed == "":
				flushComments()
				out = append(out, block{n, []string{line}})
				continue
			case strings.HasPrefix(trimmed, "#"):
				if len(comments) == 0 {
					commentStart = n
				}
				comments = append(comments, line)
				continue
			case trimmed[0] == '{' && len(out) > 0 && len(comments) == 0 && strings.TrimSpace(out[len(out)-1].lines[0]) != "":
				// an opening brace on its own line belongs to the statement above it
				prev := out[len(out)-1]
				out = out[:len(out)-1]
				cur = &prev
			default:
				cur = &block{start: n}
				if len(comments) > 0 {
					cur.start = commentStart
					cur.lines = comments
					comments = nil
				}
			}
		}
		cur.lines = append(cur.lines, line)
		if !strings.HasPrefix(trimmed, "#") {
			depth += change(trimmed, kind)
			if depth < 0 {
				depth = 0
			}
		}
		if depth == 0 && !continues(trimmed, kind) {
			out = append(out, *cur)
			cur = nil
		}
	}
	if cur != nil {
		out = append(out, *cur)
	}
	flushComments()
	return out
}

// change is how far a line opens (positive) or closes (negative) a block.
func change(line string, kind ShellKind) int {
	d := strings.Count(line, "{") - strings.Count(line, "}")
	if kind == PowerShell {
		return d + strings.Count(line, "(") - strings.Count(line, ")")
	}
	// Bash case patterns like "a)" leave parens unbalanced, so count keywords instead.
	for _, w := range strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' || r == ';' }) {
		switch w {
		case "if", "case", "do":
			d++
		case "fi", "esac", "done":
			d--
		}
	}
	return d
}

func continues(line string, kind ShellKind) bool {
	if kind == PowerShell {
		return strings.HasSuffix(line, "`")
	}
	return strings.HasSuffix(line, `\`)
}

// endClean drops blank lines left at the end where a block was taken out.
func endClean(s string) string {
	s = strings.TrimRight(s, "\r\n\t ")
	if s == "" {
		return ""
	}
	return s + "\n"
}

// Package keys renders the keys of a terminal program: the one-line key bar
// at the bottom of the screen and the key list of a help screen.
package keys

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Key is one key, or a group of keys, and what it does.
type Key struct {
	// Key is how the key is written: "q", "ctrl+c", "F1–F5".
	Key string
	// Desc says what it does.
	Desc string
}

// Style is how keys look.
type Style struct {
	// Key is the style of the key itself.
	Key lipgloss.Style
	// Desc is the style of what it does.
	Desc lipgloss.Style
	// Sep is put between a key and its description in a bar (" " when "").
	Sep string
	// Gap is put between the keys of a bar ("  " when "").
	Gap string
}

// Bar renders keys on one line: each key in s.Key, then s.Sep and its
// description in s.Desc, the keys s.Gap apart. With width above 0 it drops
// keys from the end until the line fits (at least none).
func Bar(keys []Key, s Style, width int) string {
	sep, gap := s.Sep, s.Gap
	if sep == "" {
		sep = " "
	}
	if gap == "" {
		gap = "  "
	}
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, s.Key.Render(k.Key)+s.Desc.Render(sep+k.Desc))
	}
	for n := len(parts); n > 0; n-- {
		line := strings.Join(parts[:n], gap)
		if width <= 0 || ansi.StringWidth(line) <= width {
			return line
		}
	}
	return ""
}

// List renders keys for a help screen, one per line: indent, the key in
// s.Key padded to column wide cells, then the description in s.Desc.
func List(keys []Key, s Style, indent string, column int) []string {
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		key := k.Key
		if pad := column - ansi.StringWidth(key); pad > 0 {
			key += strings.Repeat(" ", pad)
		}
		lines = append(lines, indent+s.Key.Render(key)+s.Desc.Render(k.Desc))
	}
	return lines
}

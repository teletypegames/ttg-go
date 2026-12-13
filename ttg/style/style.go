// Package style gives terminal programs the colours of the Teletype Games
// look: the same tokens as the website's (the light and the dark theme), as
// lipgloss colours that follow the terminal's background, and the styles
// built from them.
//
//	title := style.Title.Render("Storage")
//	bar := keys.Bar(k, keys.Style{Key: style.Key, Desc: style.Dim}, width) // tui/keys
package style

import "github.com/charmbracelet/lipgloss"

// The colour tokens, light and dark.
var (
	// Fg is the text.
	Fg = lipgloss.AdaptiveColor{Light: "#18181b", Dark: "#fafafa"}
	// Muted is secondary text: hints, labels, the status line.
	Muted = lipgloss.AdaptiveColor{Light: "#52525b", Dark: "#a1a1aa"}
	// Subtle is the least important text.
	Subtle = lipgloss.AdaptiveColor{Light: "#71717a", Dark: "#71717a"}
	// Surface is a raised area: the cursor bar, a dialog.
	Surface = lipgloss.AdaptiveColor{Light: "#f4f4f5", Dark: "#27272a"}
	// Line is a border.
	Line = lipgloss.AdaptiveColor{Light: "#d4d4d8", Dark: "#3f3f46"}
	// Accent is the brand green: titles, keys, the active tab.
	Accent = lipgloss.AdaptiveColor{Light: "#15803d", Dark: "#4ade80"}
	// AccentFg is text on [Accent].
	AccentFg = lipgloss.AdaptiveColor{Light: "#ffffff", Dark: "#09090b"}
	// AccentQuiet is a quiet green background: a selection.
	AccentQuiet = lipgloss.AdaptiveColor{Light: "#dcfce7", Dark: "#14532d"}
	// Info is a neutral notice and a folder.
	Info = lipgloss.AdaptiveColor{Light: "#1d4ed8", Dark: "#60a5fa"}
	// Warn is a warning.
	Warn = lipgloss.AdaptiveColor{Light: "#b45309", Dark: "#ffb000"}
	// Danger is an error.
	Danger = lipgloss.AdaptiveColor{Light: "#b91c1c", Dark: "#f87171"}
	// Good is a success; the brand uses its accent for it.
	Good = Accent
)

// The styles built from the tokens.
var (
	// Title is a heading.
	Title = lipgloss.NewStyle().Foreground(Accent).Bold(true)
	// Key is a key in a bar or a help list.
	Key = lipgloss.NewStyle().Foreground(Accent).Bold(true)
	// Dim is secondary text.
	Dim = lipgloss.NewStyle().Foreground(Muted)
	// Header is a table header.
	Header = lipgloss.NewStyle().Foreground(Muted).Bold(true)
	// Cursor is the selected row of a list.
	Cursor = lipgloss.NewStyle().Background(Surface).Foreground(Fg).Bold(true)
	// Selected is a marked item.
	Selected = lipgloss.NewStyle().Foreground(Accent)
	// TabOn is the active tab.
	TabOn = lipgloss.NewStyle().Foreground(AccentFg).Background(Accent).Bold(true).Padding(0, 1)
	// TabOff is an inactive tab.
	TabOff = lipgloss.NewStyle().Foreground(Muted).Padding(0, 1)
	// Border is a rounded frame in the line colour.
	Border = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(Line)
	// OK is a success message.
	OK = lipgloss.NewStyle().Foreground(Good).Bold(true)
	// Warning is a warning message.
	Warning = lipgloss.NewStyle().Foreground(Warn)
	// Error is an error message.
	Error = lipgloss.NewStyle().Foreground(Danger)
	// InfoText is a neutral notice or a folder name.
	InfoText = lipgloss.NewStyle().Foreground(Info)
)

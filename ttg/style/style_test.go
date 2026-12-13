package style

import (
	"regexp"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestTokensAreColours(t *testing.T) {
	hex := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	for name, c := range map[string]lipgloss.AdaptiveColor{
		"Fg": Fg, "Muted": Muted, "Subtle": Subtle, "Surface": Surface, "Line": Line, "Accent": Accent,
		"AccentFg": AccentFg, "AccentQuiet": AccentQuiet, "Info": Info, "Warn": Warn, "Danger": Danger, "Good": Good,
	} {
		if !hex.MatchString(c.Light) || !hex.MatchString(c.Dark) {
			t.Errorf("%s = %+v", name, c)
		}
	}
	if Title.Render("x") == "" || TabOn.GetPaddingLeft() != 1 {
		t.Error("styles")
	}
}

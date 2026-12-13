package keys

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

var plain = Style{Key: lipgloss.NewStyle(), Desc: lipgloss.NewStyle()}

func TestBar(t *testing.T) {
	keys := []Key{{"q", "quit"}, {"?", "help"}, {"F1–F5", "tabs"}}
	if got := Bar(keys, plain, 0); got != "q quit  ? help  F1–F5 tabs" {
		t.Errorf("bar = %q", got)
	}
	if got := Bar(keys, plain, 15); got != "q quit  ? help" {
		t.Errorf("fitted = %q", got)
	}
	if got := Bar(keys, Style{Sep: ":", Gap: " "}, 0); got != "q:quit ?:help F1–F5:tabs" {
		t.Errorf("own separators = %q", got)
	}
	if Bar(keys, plain, 3) != "" {
		t.Error("too narrow")
	}
}

func TestList(t *testing.T) {
	got := List([]Key{{"q", "quit"}, {"ctrl+c", "quit too"}}, plain, "  ", 8)
	if !reflect.DeepEqual(got, []string{"  q       quit", "  ctrl+c  quit too"}) {
		t.Errorf("list = %q", got)
	}
}

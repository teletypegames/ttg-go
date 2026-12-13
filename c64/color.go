package c64

import (
	"fmt"
	"strconv"
	"strings"
)

// Color is one of the 16 C64 colours.
type Color uint8

// The C64 colours by their usual names.
const (
	Black Color = iota
	White
	Red
	Cyan
	Purple
	Green
	Blue
	Yellow
	Orange
	Brown
	LightRed
	DarkGrey
	Grey
	LightGreen
	LightBlue
	LightGrey
)

// petsciiColor is the PETSCII control code that sets each colour.
var petsciiColor = [16]byte{0x90, 0x05, 0x1C, 0x9F, 0x9C, 0x1E, 0x1F, 0x9E, 0x81, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9A, 0x9B}

// ColorCode returns the PETSCII control code that selects c.
func ColorCode(c Color) byte { return petsciiColor[c&15] }

// ColorOfCode returns the colour a PETSCII control code selects; ok is false
// when b selects none.
func ColorOfCode(b byte) (c Color, ok bool) {
	for i, code := range petsciiColor {
		if code == b {
			return Color(i), true
		}
	}
	return 0, false
}

// ParseColor reads a colour number 0–15.
func ParseColor(s string) (Color, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 || n > 15 {
		return 0, fmt.Errorf("%q is not a C64 colour number (0–15)", s)
	}
	return Color(n), nil
}

// RGB is a 24-bit colour.
type RGB struct{ R, G, B uint8 }

// String gives the colour as "#rrggbb".
func (c RGB) String() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// ParseRGB reads "#rrggbb" or "rrggbb".
func ParseRGB(s string) (RGB, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	v, err := strconv.ParseUint(s, 16, 32)
	if len(s) != 6 || err != nil {
		return RGB{}, fmt.Errorf("%q is not a colour like #5458ff", s)
	}
	return RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)}, nil
}

// Distance is the squared distance of c and o in RGB space.
func (c RGB) Distance(o RGB) int {
	dr, dg, db := int(c.R)-int(o.R), int(c.G)-int(o.G), int(c.B)-int(o.B)
	return dr*dr + dg*dg + db*db
}

// Palette gives the RGB value of the 16 C64 colours.
type Palette struct {
	// Name is the palette's name, the VICE file name without .vpl.
	Name string
	// Colors are the RGB values by [Color].
	Colors [16]RGB
}

// Nearest returns the closest C64 colour to c and the squared distance.
func (p Palette) Nearest(c RGB) (Color, int) {
	best, bestD := Color(0), -1
	for i, q := range p.Colors {
		if d := c.Distance(q); bestD < 0 || d < bestD {
			best, bestD = Color(i), d
		}
	}
	return best, bestD
}

// DefaultPalette is the name of the palette to use when nothing else decides.
const DefaultPalette = "colodore"

// PaletteByName finds a palette of [Palettes].
func PaletteByName(name string) (Palette, bool) {
	for _, p := range Palettes {
		if p.Name == name {
			return p, true
		}
	}
	return Palette{}, false
}

// PaletteNames lists the names of [Palettes], for help texts and pickers.
func PaletteNames() []string {
	names := make([]string, len(Palettes))
	for i, p := range Palettes {
		names[i] = p.Name
	}
	return names
}

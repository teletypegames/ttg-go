package c64

import "testing"

func TestScreenCodesRoundTrip(t *testing.T) {
	for s := 0; s < 128; s++ {
		p := PetsciiOf(byte(s))
		back, ok := ScreenCodeOfPetscii(p)
		if !ok || back != byte(s) {
			t.Errorf("screen code %d → PETSCII %d → %d %v", s, p, back, ok)
		}
	}
	if _, ok := ScreenCodeOfPetscii(13); ok {
		t.Error("RETURN has a screen code")
	}
	for _, r := range "HELLO, world! 1+1=2 @[]£↑←π" {
		code, ok := ScreenCodeOf(r)
		want := r
		if r >= 'a' && r <= 'z' {
			want = r - 'a' + 'A'
		}
		if !ok || ScreenCodeRune(code, false) != want {
			t.Errorf("%q → %d → %q", r, code, ScreenCodeRune(code, false))
		}
	}
	if _, ok := ScreenCodeOf('ő'); ok {
		t.Error("ő is in the C64 font")
	}
	if ScreenCodeRune(1, true) != 'a' || ScreenCodeRune(65, true) != 'A' || ScreenCodeRune(65+128, false) != '♠' {
		t.Error("case sets or reverse video")
	}
}

func TestColors(t *testing.T) {
	for c := Black; c <= LightGrey; c++ {
		if back, ok := ColorOfCode(ColorCode(c)); !ok || back != c {
			t.Errorf("colour %d", c)
		}
	}
	if _, ok := ColorOfCode('A'); ok {
		t.Error("A selects a colour")
	}
	p, ok := PaletteByName(DefaultPalette)
	if !ok || len(PaletteNames()) != len(Palettes) {
		t.Fatal("default palette")
	}
	rgb, err := ParseRGB("#6864FF")
	if err != nil || rgb.String() != "#6864ff" {
		t.Fatalf("ParseRGB = %v %v", rgb, err)
	}
	if c, d := p.Nearest(rgb); c != LightBlue || d != 0 {
		t.Errorf("nearest = %d %d", c, d)
	}
	if _, err := ParseRGB("#12"); err == nil {
		t.Error("short colour")
	}
	if c, err := ParseColor(" 14 "); err != nil || c != LightBlue {
		t.Errorf("ParseColor = %d %v", c, err)
	}
	if _, err := ParseColor("16"); err == nil {
		t.Error("colour 16")
	}
}

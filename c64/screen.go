package c64

// ScreenCodeOf returns the screen code of a character of text in the upper
// case set (letters of either case give the capitals); ok is false for a
// character the C64 font does not have.
func ScreenCodeOf(r rune) (code byte, ok bool) {
	switch {
	case r >= 'A' && r <= 'Z':
		return byte(r - 'A' + 1), true
	case r >= 'a' && r <= 'z':
		return byte(r - 'a' + 1), true
	case r >= ' ' && r <= '?':
		return byte(r), true
	}
	switch r {
	case '@':
		return 0, true
	case '[':
		return 27, true
	case '£':
		return 28, true
	case ']':
		return 29, true
	case '↑', '^':
		return 30, true
	case '←':
		return 31, true
	case 'π':
		return 94, true
	}
	return 0, false
}

// PetsciiOf returns the PETSCII character that prints screen code s&127.
func PetsciiOf(s byte) byte {
	s &= 127
	switch {
	case s < 32:
		return s + 64
	case s < 64:
		return s
	case s < 96:
		return s + 128
	default:
		return s + 64
	}
}

// ScreenCodeOfPetscii is the reverse of [PetsciiOf] for printable PETSCII;
// ok is false for a control code.
func ScreenCodeOfPetscii(p byte) (code byte, ok bool) {
	switch {
	case p >= 32 && p < 64:
		return p, true
	case p >= 64 && p < 96:
		return p - 64, true
	case p >= 96 && p < 128:
		return p - 32, true
	case p >= 160 && p < 192:
		return p - 64, true
	case p >= 192 && p < 255:
		return p - 128, true
	case p == 255:
		return 94, true
	}
	return 0, false
}

// graphicsUpper are screen codes 64-127 of the upper case / graphics set.
var graphicsUpper = []rune("─♠│────││╮╰╯└╲╱┌┐●─♥│╭╳○♣│♦┼▒│π◥" +
	" ▌▄▔▁▏▒▕▒◤▕├▗└┐▂┌┴┬┤▎▍▐▔▔▃▘▖▝┘▘▚")

// ScreenCodeRune maps a screen code (0-127; reverse video is the caller's
// business) to a rune, in the lower/upper case set when lowercase is set.
// Graphics are the closest Unicode shapes.
func ScreenCodeRune(code byte, lowercase bool) rune {
	code &= 0x7F
	switch {
	case code == 0:
		return '@'
	case code <= 26:
		if lowercase {
			return rune('a' + code - 1)
		}
		return rune('A' + code - 1)
	case code == 27:
		return '['
	case code == 28:
		return '£'
	case code == 29:
		return ']'
	case code == 30:
		return '↑'
	case code == 31:
		return '←'
	case code < 64:
		return rune(code)
	case lowercase && code >= 65 && code <= 90:
		return rune('A' + code - 65)
	case lowercase && code == 122:
		return '✓'
	}
	return graphicsUpper[code-64]
}

// Package c64 holds the Commodore 64's text data: the 16 colours with their
// PETSCII control codes, the VICE palettes that give them RGB values, screen
// codes and their PETSCII and Unicode forms.
//
// A screen code is what the VIC-II reads from screen memory (0–127, bit 7
// reverse video); PETSCII is what the KERNAL prints. [ScreenCodeOf] turns
// text into screen codes, [PetsciiOf] and [ScreenCodeOfPetscii] convert
// between the two, and [ScreenCodeRune] shows a screen code as the closest
// Unicode character.
//
// The module is tagged with its folder as prefix: c64/v1.0.0.
package c64

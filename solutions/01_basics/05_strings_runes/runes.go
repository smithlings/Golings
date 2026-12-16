// A Go string is a read-only sequence of bytes, usually UTF-8. len(s)
// counts bytes, not characters: len("café") is 5, because é takes two bytes.
//
// A rune is one Unicode code point (an alias for int32). Ranging over a
// string decodes it rune by rune. Indexing, s[i], gives you a byte.
//
//	for i, r := range "café" { ... } // r is 'c', 'a', 'f', 'é'
//	utf8.RuneCountInString("café")   // 4
//
// TODO:
//  1. Make Length count characters (runes), not bytes.
//  2. Make Initial return the first character as a string, even when that
//     character is more than one byte. Return "" for an empty string.
package runes

import "unicode/utf8"

func Length(s string) int {
	return utf8.RuneCountInString(s)
}

func Initial(s string) string {
	for _, r := range s {
		return string(r)
	}
	return ""
}

func InitialIdiomatic(s string) string {
	_, width := utf8.DecodeRuneInString(s)
	return s[:width]
}

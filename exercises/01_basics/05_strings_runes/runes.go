// I AM NOT DONE

// A Go string is a read-only sequence of bytes, usually UTF-8. len(s)
// counts bytes, not characters: len("café") is 5, because é takes two bytes.
//
// A rune is one Unicode code point (an alias for int32). Ranging over a
// string decodes it rune by rune. Indexing, s[i], gives you a byte.
//
//	for i, r := range "café" { ... } // r is 'c', 'a', 'f', 'é'
//	utf8.RuneCountInString("café")   // 4
//
// utf8.DecodeRuneInString(s) returns the first rune of s and its width in
// bytes. For "é" the width is 2, so s[:width] is the whole character.
//
// Hard challenge: DecodeRuneInString on an empty string returns a width of 0.
// Why does InitialIdiomatic need no separate check for "" once it slices
// s[:width]?
//
// TODO:
//  1. Make Length count characters (runes), not bytes. Import "unicode/utf8".
//  2. Make Initial return the first character as a string, even when that
//     character is more than one byte. Return "" for an empty string.
//  3. Make InitialIdiomatic do the same as Initial without ranging over the
//     string or converting it.
//
// Done when: Length counts characters, not bytes, and Initial and
// InitialIdiomatic return the whole first character, even a multi-byte
// one, or "" for "".
package runes

func Length(s string) int {
	return len(s)
}

func Initial(s string) string {
	if s == "" {
		return ""
	}
	return string(s[0])
}

func InitialIdiomatic(s string) string {
	return ""
}

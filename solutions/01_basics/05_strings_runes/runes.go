// A Go string is a read-only sequence of bytes, usually UTF-8. len(s)
// counts bytes, not characters: len("café") is 5, because é takes two bytes.
//
// A rune is one Unicode code point (an alias for int32). Ranging over a
// string decodes it rune by rune. Indexing, s[i], gives you a byte.
//
//	for i, r := range "café" { ... } // r is 'c', 'a', 'f', 'é'
//	utf8.RuneCountInString("café")   // 4, with import "unicode/utf8"
//	"café"[:3]                       // "caf", the first 3 bytes
//	string(r)                        // turns a rune back into text
//
// utf8.DecodeRuneInString(s) returns the first rune of s and its width in
// bytes. For "é" the width is 2.
//
// A function with a result needs a return at its end too, also after a loop that has
// one inside: with an empty string the loop does not run at all. Without it, Go says
// "missing return".
//
// To see what a variable holds, print it: fmt.Println("s is", s), with import "fmt".
// The runner shows that above the first --- FAIL, as long as a test fails.
//
// Hard challenge: what does DecodeRuneInString return for an empty string,
// and why can InitialIdiomatic do without a separate check for ""?
//
// TODO:
//  1. Make Length count characters (runes), not bytes.
//  2. Make Initial return the first character as a string, even when that
//     character is more than one byte. Return "" for an empty string.
//  3. Make InitialIdiomatic do the same as Initial without ranging over the
//     string or converting it.
//
// Done when: Length counts characters, not bytes, and Initial and
// InitialIdiomatic return the whole first character, even a multi-byte
// one, or "" for "".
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

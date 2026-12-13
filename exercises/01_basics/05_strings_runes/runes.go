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
// TODO:
//  1. Make Length count characters (runes), not bytes.
//  2. Make Initial return the first character as a string, even when that
//     character is more than one byte. Return "" for an empty string.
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

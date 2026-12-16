// I AM NOT DONE

// A Go string is a read-only sequence of bytes, usually UTF-8. len(s)
// counts bytes, not characters: len("café") is 5, because é takes two bytes.
//
// A rune is one Unicode code point (an alias for int32). Ranging over a
// string decodes it rune by rune. Indexing, s[i], gives you a byte.
//
//			for i, r := range "café" { ... } // r is 'c', 'a', 'f', 'é'
//			utf8.RuneCountInString("café")   // 4
//
//
//		 Hard Challenge:
//	     in writing code, we learn how to use something we don't know.
//		 try finding out what RuneCount outputs and see how you can use that
//
//		 while slices are not yet covered, you just need to know that the annotation is s[low:high:max]
//		 in this case, we just need high, which means s[:i], where i is the width
//
// TODO:
//  1. Make Length count characters (runes), not bytes.
//  2. Make Initial return the first character as a string, even when that
//     character is more than one byte. Return "" for an empty string.
//  3. Attempt the hard challenge.
package runes

func Length(s string) int {
	return len(s)
}

// iterate with a loop for the string
func Initial(s string) string {
	if s == "" {
		return ""
	}
	return string(s[0])
}

// some letters have a 1 byte width, while some others are larger
func InitialIdiomatic(s string) string {
	// using a width is more idiomatic, not only because it removes the need to use a loop
	// but it also removes the need to check the input with a guard (with of 0 is naturally 0)
	return string(s[0])
}

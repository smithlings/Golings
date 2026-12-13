// I AM NOT DONE

// Mixed: maps, slices, sorting, strings and conversions.
//
// Build a tiny search index: which lines does each word appear on?
//
//		Index([]string{"Go is fun", "is it?"})
//		// map[fun:[1] go:[1] is:[1 2] it?:[2]]
//
//	  - lines are numbered from 1
//	  - words come from strings.Fields and are lowercased
//	  - a word that repeats on one line lists that line once
//	    (slices.Contains, or check the last element)
//
// Summary renders the index one word per line, words sorted, line numbers
// joined with commas:
//
//	fun: 1
//	go: 1
//	is: 1,2
//
// Appending to a nil slice stored in a map works: m[k] = append(m[k], v).
//
// TODO: implement Index and Summary.
package wordindex

func Index(lines []string) map[string][]int {
	return nil
}

func Summary(index map[string][]int) string {
	return ""
}

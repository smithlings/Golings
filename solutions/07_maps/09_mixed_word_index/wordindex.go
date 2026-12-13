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

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func Index(lines []string) map[string][]int {
	index := make(map[string][]int)
	for i, line := range lines {
		lineNo := i + 1
		for _, word := range strings.Fields(line) {
			word = strings.ToLower(word)
			if seen := index[word]; len(seen) > 0 && seen[len(seen)-1] == lineNo {
				continue
			}
			index[word] = append(index[word], lineNo)
		}
	}
	return index
}

func Summary(index map[string][]int) string {
	var b strings.Builder
	for _, word := range slices.Sorted(maps.Keys(index)) {
		numbers := make([]string, 0, len(index[word]))
		for _, n := range index[word] {
			numbers = append(numbers, strconv.Itoa(n))
		}
		fmt.Fprintf(&b, "%s: %s\n", word, strings.Join(numbers, ","))
	}
	return b.String()
}

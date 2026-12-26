package c06

import "strings"

func TagsOf(line string) []string {
	var tags []string
	for _, word := range strings.Fields(line) {
		if strings.HasPrefix(word, "#") {
			tags = append(tags, word[1:])
		}
	}
	return tags
}

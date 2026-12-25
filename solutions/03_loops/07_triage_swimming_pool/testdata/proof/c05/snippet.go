package c05

func Show(name string, put func(cell int, letter rune)) {
	for i, letter := range name {
		put(i, letter)
	}
}

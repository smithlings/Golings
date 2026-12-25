package c07

type Branch struct {
	Name    string
	waiting map[string][]string
}

func OpenBranch(name string) *Branch {
	return &Branch{Name: name}
}

func (b *Branch) Position(title string) int {
	return len(b.waiting[title]) + 1
}

func (b *Branch) Join(title, reader string) {
	b.waiting[title] = append(b.waiting[title], reader)
}

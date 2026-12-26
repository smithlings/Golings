package c06

type Garden struct {
	Name  string
	tools map[string]bool
}

func (g *Garden) Discard(tool string) {
	delete(g.tools, tool)
}

func (g *Garden) Has(tool string) bool {
	return g.tools[tool]
}

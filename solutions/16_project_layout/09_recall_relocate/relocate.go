// A refactoring tool plans a change to a project's layout before touching
// any files. A Plan lists the directories of a module, and Move previews
// what the plan would be if every directory moved under a new parent, for
// example from "store" to "internal/store". The caller shows the preview
// and only then applies it, so the plan being previewed must stay as it
// was.
//
// After a preview the tool reports that the original plan has changed too.
// An idea from an earlier chapter is wrong in this code.
//
// Done when: Move(p, parent) returns a Plan with the same Module and every
// Dir path prefixed with parent and a slash, and leaves p, including the
// Dirs it lists, as it was.
package relocate

import "slices"

type Dir struct {
	Path string
	Main bool // the directory holds a main package
}

type Plan struct {
	Module string
	Dirs   []Dir
}

// Move returns the plan p would become with all its directories under parent.
func Move(p Plan, parent string) Plan {
	p.Dirs = slices.Clone(p.Dirs)
	for i := range p.Dirs {
		p.Dirs[i].Path = parent + "/" + p.Dirs[i].Path
	}
	return p
}

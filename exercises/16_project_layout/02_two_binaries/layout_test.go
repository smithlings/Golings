package twobinaries

import (
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const project = "testdata/project"

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	pkgs := gotool.Packages(t, project)
	want := map[string]string{"cmd/todo": "main", "cmd/todo-server": "main", "internal/store": "store"}
	for dir, name := range want {
		if pkgs[dir] != name {
			t.Errorf("want package %s in %s/, found %q", name, dir, pkgs[dir])
		}
	}
	if _, ok := pkgs["."]; ok {
		t.Errorf("there is still a package at the project root. Each command gets its own cmd/<name>/")
	}
}

func TestBuilds(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	got := gotool.Run(t, project, "run", "./cmd/todo")
	if want := "- renew passport\n- book dentist\n"; got != want {
		t.Errorf("go run ./cmd/todo printed %q, want %q", got, want)
	}
}

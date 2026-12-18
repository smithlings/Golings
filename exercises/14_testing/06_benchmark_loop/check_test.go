package benchmarkloop

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

// This file grades your work. You can read it, but don't edit it.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCheckBenchmarkUsesLoop(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "render_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var bench *ast.FuncDecl
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "BenchmarkRender" {
			bench = fn
		}
	}
	if bench == nil {
		t.Fatal("render_test.go has no BenchmarkRender function")
	}
	var loops, renders bool
	ast.Inspect(bench, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ForStmt:
			if call, ok := n.Cond.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Loop" {
					loops = true
				}
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "Render" {
				renders = true
			}
		}
		return true
	})
	if !loops {
		t.Error("BenchmarkRender has no `for b.Loop()` loop. A b.N loop may measure the same, but this exercise teaches b.Loop")
	}
	if !renders {
		t.Error("BenchmarkRender never calls Render")
	}
}

func TestCheckRenderAllocations(t *testing.T) {
	rows := make([]string, 1000)
	for i := range rows {
		rows[i] = fmt.Sprintf("item-%d", i)
	}
	allocs := testing.AllocsPerRun(5, func() { Render(rows) })
	if allocs > 20 {
		t.Errorf("Render allocates %.0f times for 1000 rows, want at most 20: += copies the whole string so far on every row", allocs)
	}
}

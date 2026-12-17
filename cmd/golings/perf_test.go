package main

import (
	"testing"
)

func TestParseBench(t *testing.T) {
	out := `goos: linux
BenchmarkTruncate-8     	 5000000	       230.5 ns/op	      64 B/op	       2 allocs/op
BenchmarkPlain          	 100	  12 ns/op
BenchmarkNoMem-16	1000	3 ns/op	extra
BenchmarkBroken-8	nope
PASS
ok  	x	1.2s
`
	got := parseBench(out)
	want := map[string]bench{
		"BenchmarkTruncate": {ns: 230.5, bytes: 64, allocs: 2},
		"BenchmarkPlain":    {ns: 12},
		"BenchmarkNoMem":    {ns: 3},
	}
	if len(got) != len(want) {
		t.Fatalf("parseBench = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("parseBench[%s] = %+v, want %+v", k, got[k], v)
		}
	}
}

func TestBand(t *testing.T) {
	tests := []struct {
		mine, ref float64
		want      string
	}{
		{0, 0, "the same"},
		{5, 5, "the same"},
		{2, 0, "more (the reference uses none)"},
		{0, 2, "less (you use none)"},
		{140, 100, "about the same"},
		{100, 140, "about the same"},
		{200, 100, "about 2x more"},
		{260, 100, "about 2.5x more"},
		{100, 300, "about 3x less"},
		{1234, 100, "about 12x more"},
	}
	for _, tc := range tests {
		if got := band(tc.mine, tc.ref); got != tc.want {
			t.Errorf("band(%v, %v) = %q, want %q", tc.mine, tc.ref, got, tc.want)
		}
	}
}

func TestHasBenchmark(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"a_test.go": "package a\n\nfunc TestA(t *testing.T) {}\n"})
	if hasBenchmark(dir) {
		t.Error("hasBenchmark = true with no benchmark")
	}
	write(t, dir, map[string]string{"b_test.go": "package a\n\nfunc BenchmarkB(b *testing.B) {}\n"})
	if !hasBenchmark(dir) {
		t.Error("hasBenchmark = false with a benchmark")
	}
}

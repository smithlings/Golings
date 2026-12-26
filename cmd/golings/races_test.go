package main

import "testing"

func TestTrimRaces(t *testing.T) {
	race := func(field string) string {
		return raceFence + "\nWARNING: DATA RACE\nRead at " + field + "\n" + raceFence + "\n"
	}
	const fail = "--- FAIL: TestSum (0.00s)\n    sum_test.go:9: Sum = 1, want 2\n"
	for _, tc := range []struct{ name, out, want string }{
		{"no race", fail + "FAIL\n", fail + "FAIL\n"},
		{"one", race("a") + fail + "FAIL\n", fail + "FAIL\n\n" + race("a")},
		{"three", race("a") + race("b") + fail + race("c") + "FAIL\n",
			fail + "FAIL\n\n" + race("a") + "This is the first of 3 race reports. To see them all, run go test -race yourself.\n"},
		{"report cut off", fail + raceFence + "\nWARNING: DATA RACE\nRead at a", fail[:len(fail)-1] + "\n\n" + raceFence + "\nWARNING: DATA RACE\nRead at a\n"},
		{"a fence that is no race", raceFence + "\nhello\n", raceFence + "\nhello\n"},
	} {
		if got := trimRaces(tc.out); got != tc.want {
			t.Errorf("%s: trimRaces =\n%s\nwant\n%s", tc.name, got, tc.want)
		}
	}
}

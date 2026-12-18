package slowreport

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/smithlings/golings/internal/gotool"
	"os"
	"strings"
	"testing"
)

// month returns n sale lines from about n/4 distinct customers.
func month(n int) []string {
	lines := make([]string, n)
	for i := range n {
		lines[i] = fmt.Sprintf("2026-03-%02d cust-%05d SKU-%03d %d", 1+i%28, (i*7919)%(n/4), i%300, 100+i%5000)
	}
	return lines
}

func TestBuild(t *testing.T) {
	got, err := Build([]string{
		"2026-03-01 cust-1 SKU-1 1000",
		"2026-03-01 cust-2 SKU-2 250",
		"2026-03-02 cust-1 SKU-2 900",
		"2026-03-02 cust-3 SKU-3 5",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "rows: 4\ncustomers: 3\nSKU-2 11.50\nSKU-1 10.00\nSKU-3 0.05\n"
	if got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}
	if _, err := Build([]string{"2026-03-01 cust-1 SKU-1"}); err == nil {
		t.Error("Build accepted a row with no amount")
	}
}

func BenchmarkBuild(b *testing.B) {
	lines := month(40000)
	for b.Loop() {
		if _, err := Build(lines); err != nil {
			b.Fatal(err)
		}
	}
}

// The answer is stored as a hash so it is not in the repo in plain text.
const answerHash = "7117fff2d0fd294462b3c802b7cb8753579f23f3946b99cf55f38e873f013f10"

func TestAnswer(t *testing.T) {
	gotool.RequireRelease(t)
	raw, err := os.ReadFile("ANSWER")
	if err != nil {
		t.Fatal("no ANSWER file yet: profile BenchmarkBuild and write the hot function's name in ANSWER")
	}
	name := strings.TrimSpace(string(raw))
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:] // accept slowreport.name as well as name
	}
	// The name alone is not enough: the profile of BenchmarkBuild has to be
	// in cpu.out, and the function has to show up in it.
	if _, err := os.Stat("cpu.out"); err != nil {
		t.Fatal("no cpu.out yet: write the CPU profile of BenchmarkBuild there (go test -run '^$' -bench Build -cpuprofile cpu.out), then read it with go tool pprof")
	}
	top := gotool.Run(t, ".", "tool", "pprof", "-top", "-nodecount=40", "cpu.out")
	if !strings.Contains(top, "slow_report.Build") || !strings.Contains(top, "slow_report."+name) {
		t.Errorf("cpu.out is not a profile of BenchmarkBuild that shows %q: profile this package's benchmark and read the result", name)
	}
	sum := sha256.Sum256([]byte(name))
	if hex.EncodeToString(sum[:]) != answerHash {
		t.Errorf("ANSWER says %q, and the profile blames another function. Sort by time spent in the function itself (flat), not including callees (cum), and take the first line from this package", name)
	}
}

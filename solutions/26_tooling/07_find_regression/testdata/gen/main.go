// Command gen builds the git history that 07_find_regression ships as
// testdata/history.bundle. Run it from this exercise's solution directory
// and copy the result to the exercise:
//
//	go run ./testdata/gen testdata/history.bundle
//	cp testdata/history.bundle ../../../exercises/26_tooling/07_find_regression/testdata/
//
// Dates, names and file contents are fixed, so the commit hashes are the
// same on every run.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type step struct {
	subject string
	edit    func(files map[string]string)
}

// replace swaps old for new in a file and panics when old is missing, so a
// typo in a step cannot pass silently.
func replace(files map[string]string, name, old, new string) {
	if !strings.Contains(files[name], old) {
		log.Fatalf("%s: %q not found", name, old)
	}
	files[name] = strings.Replace(files[name], old, new, 1)
}

const mainV1 = `package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: invoice FILE")
	}
	lines, err := readLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	net := sum(lines)
	fmt.Println("total", money(net+tax(net)))
}
`

const totalV1 = `package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Line is one row of the order file: sku,qty,price_cents.
type Line struct {
	SKU   string
	Qty   int
	Cents int
}

func readLines(path string) ([]Line, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines []Line
	s := bufio.NewScanner(f)
	for s.Scan() {
		fields := strings.Split(s.Text(), ",")
		qty, _ := strconv.Atoi(fields[1])
		cents, _ := strconv.Atoi(fields[2])
		lines = append(lines, Line{fields[0], qty, cents})
	}
	return lines, s.Err()
}

func sum(lines []Line) int {
	total := 0
	for _, l := range lines {
		total += l.Qty * l.Cents
	}
	return total
}

func tax(net int) int {
	return (net*19 + 50) / 100
}
`

const formatV1 = `package main

import "fmt"

func money(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
`

// march.csv: net 100003 cents, tax 19001 when rounded, 19000 when truncated.
const march = `SKU-1,2,25000
SKU-2,1,30000
SKU-3,1,20003
`

func steps() []step {
	return []step{
		{"initial invoice tool", func(f map[string]string) {
			f["go.mod"] = "module example.com/invoice\n\ngo 1.27\n"
			f["main.go"] = mainV1
			f["total.go"] = totalV1
			f["format.go"] = formatV1
			f["march.csv"] = march
		}},
		{"add README", func(f map[string]string) {
			f["README.md"] = "# invoice\n\nPrints the gross total of an order file.\n\n    go run . march.csv\n"
		}},
		{"readLines: report the line number of bad rows", func(f map[string]string) {
			replace(f, "total.go", "\"bufio\"\n", "\"bufio\"\n\t\"fmt\"\n")
			replace(f, "total.go", "\tfor s.Scan() {\n\t\tfields := strings.Split(s.Text(), \",\")\n",
				"\tfor n := 1; s.Scan(); n++ {\n\t\tfields := strings.Split(s.Text(), \",\")\n\t\tif len(fields) != 3 {\n\t\t\treturn nil, fmt.Errorf(\"line %d: want 3 fields, got %d\", n, len(fields))\n\t\t}\n")
		}},
		{"README: document the file format", func(f map[string]string) {
			f["README.md"] += "\nEach line is `sku,qty,price_cents`.\n"
		}},
		{"main: wrap the read error", func(f map[string]string) {
			replace(f, "main.go", "\t\tlog.Fatal(err)\n\t}\n\tnet", "\t\tlog.Fatalf(\"read %s: %v\", os.Args[1], err)\n\t}\n\tnet")
		}},
		{"readLines: check the quantity", func(f map[string]string) {
			replace(f, "total.go", "\t\tqty, _ := strconv.Atoi(fields[1])\n",
				"\t\tqty, err := strconv.Atoi(fields[1])\n\t\tif err != nil {\n\t\t\treturn nil, fmt.Errorf(\"line %d: qty: %w\", n, err)\n\t\t}\n")
		}},
		{"readLines: check the price", func(f map[string]string) {
			replace(f, "total.go", "\t\tcents, _ := strconv.Atoi(fields[2])\n",
				"\t\tcents, err := strconv.Atoi(fields[2])\n\t\tif err != nil {\n\t\t\treturn nil, fmt.Errorf(\"line %d: price: %w\", n, err)\n\t\t}\n")
		}},
		{"add april orders", func(f map[string]string) {
			f["april.csv"] = "SKU-1,1,25000\nSKU-4,2,1250\n"
		}},
		{"Line: use keyed fields", func(f map[string]string) {
			replace(f, "total.go", "Line{fields[0], qty, cents}", "Line{SKU: fields[0], Qty: qty, Cents: cents}")
		}},
		{"readLines: trim spaces around fields", func(f map[string]string) {
			replace(f, "total.go", "strconv.Atoi(fields[1])", "strconv.Atoi(strings.TrimSpace(fields[1]))")
			replace(f, "total.go", "strconv.Atoi(fields[2])", "strconv.Atoi(strings.TrimSpace(fields[2]))")
		}},
		{"readLines: skip blank lines", func(f map[string]string) {
			replace(f, "total.go", "\t\tfields := strings.Split(s.Text(), \",\")\n",
				"\t\tif strings.TrimSpace(s.Text()) == \"\" {\n\t\t\tcontinue\n\t\t}\n\t\tfields := strings.Split(s.Text(), \",\")\n")
		}},
		{"README: mention blank lines", func(f map[string]string) {
			f["README.md"] += "Blank lines are ignored.\n"
		}},
		{"money: handle negative amounts", func(f map[string]string) {
			replace(f, "format.go", "func money(cents int) string {\n",
				"func money(cents int) string {\n\tif cents < 0 {\n\t\treturn \"-\" + money(-cents)\n\t}\n")
		}},
		{"split tax into its own file", func(f map[string]string) {
			replace(f, "total.go", "\nfunc tax(net int) int {\n\treturn (net*19 + 50) / 100\n}\n", "")
			f["tax.go"] = "package main\n\nfunc tax(net int) int {\n\treturn (net*19 + 50) / 100\n}\n"
		}},
		{"tax: name the rate", func(f map[string]string) {
			replace(f, "tax.go", "package main\n\nfunc", "package main\n\n// rate is the VAT rate in percent.\nconst rate = 19\n\nfunc")
			replace(f, "tax.go", "net*19", "net*rate")
		}},
		{"readLines: read comment lines", func(f map[string]string) {
			replace(f, "total.go", "if strings.TrimSpace(s.Text()) == \"\" {",
				"if t := strings.TrimSpace(s.Text()); t == \"\" || strings.HasPrefix(t, \"#\") {")
		}},
		{"add a header comment to march.csv", func(f map[string]string) {
			f["march.csv"] = "# March orders\n" + f["march.csv"]
		}},
		{"main: accept several files", func(f map[string]string) {
			replace(f, "main.go", "\tif len(os.Args) != 2 {\n\t\tlog.Fatal(\"usage: invoice FILE\")\n\t}\n\tlines, err := readLines(os.Args[1])\n\tif err != nil {\n\t\tlog.Fatalf(\"read %s: %v\", os.Args[1], err)\n\t}\n",
				"\tif len(os.Args) < 2 {\n\t\tlog.Fatal(\"usage: invoice FILE...\")\n\t}\n\tvar lines []Line\n\tfor _, path := range os.Args[1:] {\n\t\tmore, err := readLines(path)\n\t\tif err != nil {\n\t\t\tlog.Fatalf(\"read %s: %v\", path, err)\n\t\t}\n\t\tlines = append(lines, more...)\n\t}\n")
		}},
		{"rename sum to net", func(f map[string]string) {
			replace(f, "total.go", "func sum(lines []Line) int {", "func netTotal(lines []Line) int {")
		}},
		{"main: use netTotal", func(f map[string]string) {
			replace(f, "main.go", "net := sum(lines)", "net := netTotal(lines)")
		}},
		{"README: several files", func(f map[string]string) {
			replace(f, "README.md", "go run . march.csv", "go run . march.csv april.csv")
		}},
		{"tax: document rounding", func(f map[string]string) {
			replace(f, "tax.go", "func tax(net int) int {", "// tax returns the VAT on net, rounded half up to the cent.\nfunc tax(net int) int {")
		}},
		{"money: use strconv", func(f map[string]string) {
			f["format.go"] = "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n)\n\nfunc money(cents int) string {\n\tif cents < 0 {\n\t\treturn \"-\" + money(-cents)\n\t}\n\treturn strconv.Itoa(cents/100) + \".\" + fmt.Sprintf(\"%02d\", cents%100)\n}\n"
		}},
		{"tax: compute per line", func(f map[string]string) {
			replace(f, "tax.go", "// tax returns", "// lineTax returns the VAT on one line, rounded half up.\nfunc lineTax(l Line) int {\n\treturn tax(l.Qty * l.Cents)\n}\n\n// tax returns")
		}},
		{"tax: revert per-line tax, totals are taxed once", func(f map[string]string) {
			replace(f, "tax.go", "// lineTax returns the VAT on one line, rounded half up.\nfunc lineTax(l Line) int {\n\treturn tax(l.Qty * l.Cents)\n}\n\n", "")
		}},
		{"tax: keep the rate in one place", func(f map[string]string) {
			replace(f, "tax.go", "\treturn (net*rate + 50) / 100\n", "\treturn percent(net, rate)\n")
			f["tax.go"] += "\n// percent returns p percent of n, rounded half up.\nfunc percent(n, p int) int {\n\treturn (n*p + 50) / 100\n}\n"
		}},
		{"money: drop the strconv round trip", func(f map[string]string) {
			f["format.go"] = "package main\n\nimport \"fmt\"\n\nfunc money(cents int) string {\n\tif cents < 0 {\n\t\treturn \"-\" + money(-cents)\n\t}\n\treturn fmt.Sprintf(\"%d.%02d\", cents/100, cents%100)\n}\n"
		}},
		{"percent: simplify", func(f map[string]string) {
			replace(f, "tax.go", "\treturn (n*p + 50) / 100\n", "\treturn n * p / 100\n")
		}},
		{"README: example output", func(f map[string]string) {
			f["README.md"] += "\nExample:\n\n    $ go run . march.csv\n    total 1190.04\n"
		}},
		{"main: print the net total too", func(f map[string]string) {
			replace(f, "main.go", "\tfmt.Println(\"total\", money(net+tax(net)))\n", "\tfmt.Println(\"net\", money(net))\n\tfmt.Println(\"total\", money(net+tax(net)))\n")
		}},
		{"add may orders", func(f map[string]string) {
			f["may.csv"] = "SKU-2,2,30000\n# returned\nSKU-3,1,6667\n"
		}},
		{"readLines: reject negative quantities", func(f map[string]string) {
			replace(f, "total.go", "\t\tcents, err :=", "\t\tif qty < 0 {\n\t\t\treturn nil, fmt.Errorf(\"line %d: negative qty %d\", n, qty)\n\t\t}\n\t\tcents, err :=")
		}},
		{"tax: move the rate next to percent", func(f map[string]string) {
			replace(f, "tax.go", "// rate is the VAT rate in percent.\nconst rate = 19\n\n", "")
			f["tax.go"] += "\n// rate is the VAT rate in percent.\nconst rate = 19\n"
		}},
		{"ignore built binaries", func(f map[string]string) {
			f[".gitignore"] = "/invoice\n"
		}},
		{"Line: document fields", func(f map[string]string) {
			replace(f, "total.go", "\tQty   int\n\tCents int\n", "\tQty   int // units ordered\n\tCents int // price of one unit\n")
		}},
		{"main: exit 2 on usage errors", func(f map[string]string) {
			replace(f, "main.go", "\t\tlog.Fatal(\"usage: invoice FILE...\")\n", "\t\tfmt.Fprintln(os.Stderr, \"usage: invoice FILE...\")\n\t\tos.Exit(2)\n")
		}},
		{"money: thousands are not grouped", func(f map[string]string) {
			replace(f, "format.go", "func money(", "// money formats cents as units and cents. It does not group thousands.\nfunc money(")
		}},
		{"readLines: name the scanner lines", func(f map[string]string) {
			replace(f, "total.go", "\ts := bufio.NewScanner(f)\n", "\ts := bufio.NewScanner(f) // one order line per row\n")
		}},
		{"README: tax is 19%", func(f map[string]string) {
			f["README.md"] += "\nVAT is 19%, added to the net total once.\n"
		}},
		{"tax: test-friendly signature", func(f map[string]string) {
			replace(f, "tax.go", "func tax(net int) int {\n\treturn percent(net, rate)\n}", "func tax(net int) int {\n\treturn taxAt(net, rate)\n}\n\nfunc taxAt(net, r int) int {\n\treturn percent(net, r)\n}")
		}},
	}
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: gen OUT.bundle")
	}
	out, err := filepath.Abs(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "history")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if b, err := cmd.CombinedOutput(); err != nil {
			log.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, b)
		}
	}
	git("init", "-q", "-b", "main")
	files := map[string]string{}
	start := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	for i, s := range steps() {
		s.edit(files)
		for name, body := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
				log.Fatal(err)
			}
		}
		when := start.Add(time.Duration(i) * 7 * time.Hour).Format(time.RFC3339)
		cmd := exec.Command("git", "-c", "user.name=Dana Ops", "-c", "user.email=dana@example.com",
			"commit", "-q", "-m", s.subject)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+when, "GIT_COMMITTER_DATE="+when,
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		git("add", "-A")
		if b, err := cmd.CombinedOutput(); err != nil {
			log.Fatalf("commit %q: %v\n%s", s.subject, err, b)
		}
		if i == 4 {
			git("tag", "v1.0")
		}
	}
	git("bundle", "create", out, "--all")
	fmt.Println("wrote", out)
}

package report

import (
	"os"
	"testing"
)

func TestWrite(t *testing.T) {
	dir, err := os.MkdirTemp("", "report-test")
	if err != nil {
		t.Fatal(err)
	}

	path, err := Write(dir, []string{"sku,qty", "A-1,4"})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "sku,qty\nA-1,4\n"; string(data) != want {
		t.Errorf("report.csv = %q, want %q", data, want)
	}
}

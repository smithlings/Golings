package report

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestWriteReport(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteReport(&buf, []Row{{"billing", 3}, {"auth", 0}}); err != nil {
		t.Fatal(err)
	}
	want := "billing  3\nauth     0\n"
	if buf.String() != want {
		t.Errorf("WriteReport wrote %q, want %q", buf.String(), want)
	}
}

func TestCountErrors(t *testing.T) {
	log := "level=info msg=start\nlevel=error msg=timeout\nlevel=warn msg=slow\nlevel=error msg=refused\n"
	n, err := CountErrors(strings.NewReader(log))
	if err != nil || n != 2 {
		t.Errorf("CountErrors = %d, %v; want 2, nil", n, err)
	}
}

func TestCountErrorsReadFails(t *testing.T) {
	errReset := errors.New("connection reset")
	source := io.MultiReader(strings.NewReader("level=error msg=timeout\n"), iotest.ErrReader(errReset))
	if n, err := CountErrors(source); !errors.Is(err, errReset) {
		t.Errorf("CountErrors = %d, %v for a source that fails after one line, want the error %q", n, err, errReset)
	}
}

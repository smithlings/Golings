package track

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRead(t *testing.T) {
	walk, err := Read(strings.NewReader("1000 0\n1060 80\n1120 170\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := walk.Duration(); got != 2*time.Minute {
		t.Errorf("Duration = %v, want 2m", got)
	}
	if got := walk.Stats(); got.Points != 3 || got.Metres != 170 {
		t.Errorf("Stats = %+v, want 3 points and 170 metres", got)
	}
}

func TestReadRefusesOtherText(t *testing.T) {
	if _, err := Read(strings.NewReader("1000 0\nhello\n")); !errors.Is(err, ErrFormat) {
		t.Errorf("got %v, want ErrFormat", err)
	}
}

func TestPauses(t *testing.T) {
	const text = "1000 0\n1060 80\n2260 85\n2320 170\n" // twenty minutes of rest
	walk, err := ReadWith(strings.NewReader(text), Options{PauseAfter: 10 * time.Minute, MaxPoints: 100})
	if err != nil {
		t.Fatal(err)
	}
	if got := walk.Pauses(); len(got) != 1 || got[0].Length != 20*time.Minute {
		t.Errorf("Pauses = %v, want one of 20m", got)
	}
	if got := walk.Duration(); got != 2*time.Minute {
		t.Errorf("Duration = %v, want 2m", got)
	}
}

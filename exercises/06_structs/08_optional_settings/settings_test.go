package settings

import (
	"fmt"
	"testing"
)

// show writes settings with the values behind the pointers.
func show(s *Settings) string {
	if s == nil {
		return "no settings at all (nil)"
	}
	margin, duplex := "not set", "not set"
	if s.MarginMM != nil {
		margin = fmt.Sprint(*s.MarginMM)
	}
	if s.Duplex != nil {
		duplex = fmt.Sprint(*s.Duplex)
	}
	return fmt.Sprintf("paper %q, copies %d, margin %s, duplex %s", s.Paper, s.Copies, margin, duplex)
}

const (
	wantDefaults = `paper "A4", copies 1, margin 10, duplex true`
	wantPhoto    = `paper "", copies 0, margin 0, duplex false`
)

func check(t *testing.T, name string, got *Settings, want string) {
	t.Helper()
	if got := show(got); got != want {
		t.Errorf("%s\n got %s\nwant %s", name, got, want)
	}
}

func TestDefaultsAndPhoto(t *testing.T) {
	check(t, "Defaults()", Defaults(), wantDefaults)
	check(t, "Photo()", Photo(), wantPhoto)
}

func TestApply(t *testing.T) {
	two, five, yes, no := 2, 5, true, false
	for _, tt := range []struct {
		name      string
		base, job *Settings
		want      string
	}{
		{"a job that says nothing", Defaults(), &Settings{}, wantDefaults},
		{"a photo", Defaults(), Photo(), `paper "A4", copies 1, margin 0, duplex false`},
		{"three copies on A3", Defaults(), &Settings{Paper: "A3", Copies: 3}, `paper "A3", copies 3, margin 10, duplex true`},
		{"a wider margin than a photo", Photo(), &Settings{MarginMM: &five}, `paper "", copies 0, margin 5, duplex false`},
		{"both sides again", Photo(), &Settings{Duplex: &yes}, `paper "", copies 0, margin 0, duplex true`},
		{"nobody sets the paper or the sides", &Settings{MarginMM: &two}, &Settings{Copies: 4}, `paper "", copies 4, margin 2, duplex not set`},
		{"nobody sets the margin", &Settings{Duplex: &no}, &Settings{}, `paper "", copies 0, margin not set, duplex false`},
	} {
		check(t, "Apply for "+tt.name, Apply(tt.base, tt.job), tt.want)
	}
}

// change writes new values through the pointers of s.
func change(s *Settings) {
	s.Paper, s.Copies = "letter", 99
	if s.MarginMM != nil {
		*s.MarginMM = 77
	}
	if s.Duplex != nil {
		*s.Duplex = !*s.Duplex
	}
}

func TestNothingShared(t *testing.T) {
	change(Defaults())
	check(t, "Defaults(), after someone changed the Settings of an earlier call", Defaults(), wantDefaults)
	change(Photo())
	check(t, "Photo(), after someone changed the Settings of an earlier call", Photo(), wantPhoto)

	base, job := Defaults(), Photo()
	change(Apply(base, job))
	check(t, "base, after someone changed the result of Apply(base, job)", base, wantDefaults)
	check(t, "job, after someone changed the result of Apply(base, job)", job, wantPhoto)

	base, job = Defaults(), &Settings{}
	change(Apply(base, job))
	check(t, "base, after someone changed the result of Apply(base, a job that says nothing)", base, wantDefaults)
}

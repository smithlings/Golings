// Wrong: a margin of 0 is taken for no margin at all.

package settings

type Settings struct {
	Paper    string // "" means not set
	Copies   int    // 0 means not set
	MarginMM *int   // nil means not set
	Duplex   *bool  // print on both sides, nil means not set
}

// Defaults returns what the printer uses when nobody says anything.
func Defaults() *Settings {
	return &Settings{Paper: "A4", Copies: 1, MarginMM: new(10), Duplex: new(true)}
}

// Photo returns what the photo button adds to a job.
func Photo() *Settings {
	return &Settings{MarginMM: new(0), Duplex: new(false)}
}

// Apply returns the settings for a job, with base for what the job leaves open.
func Apply(base, job *Settings) *Settings {
	merged := new(Settings)
	for _, s := range []*Settings{base, job} { // the job comes last, so it wins
		if s.Paper != "" {
			merged.Paper = s.Paper
		}
		if s.Copies != 0 {
			merged.Copies = s.Copies
		}
		if s.MarginMM != nil && *s.MarginMM != 0 {
			merged.MarginMM = new(*s.MarginMM)
		}
		if s.Duplex != nil {
			merged.Duplex = new(*s.Duplex)
		}
	}
	return merged
}

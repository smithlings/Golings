// Sound: copies base, lets the job write over it, and then gives both pointers a value of their own.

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
	merged := *base
	if job.Paper != "" {
		merged.Paper = job.Paper
	}
	if job.Copies != 0 {
		merged.Copies = job.Copies
	}
	if job.MarginMM != nil {
		merged.MarginMM = job.MarginMM
	}
	if job.Duplex != nil {
		merged.Duplex = job.Duplex
	}
	merged.MarginMM = own(merged.MarginMM)
	merged.Duplex = own(merged.Duplex)
	return &merged
}

// own returns a pointer to a copy of the value behind p.
func own[T any](p *T) *T {
	if p == nil {
		return nil
	}
	return new(*p)
}

// Sometimes 0 is a real answer, and "nobody said anything" is another one. A plain
// int cannot tell them apart. A pointer can: nil means nothing was said.
//
// Three ways to get a pointer to something new:
//
//	door := &Door{Colour: "red"}   // a struct with some fields filled in
//	door := new(Door)              // an empty one, the same as &Door{}
//	steps := new(12)               // a *int that points to a new 12
//
// The third one is needed because &12 does not compile: a number has no address.
// (Before Go 1.26, people wrote a small helper function for this.)
//
// Everybody who holds a pointer can change what it points to. Two structs that
// contain the same pointer share one value.
//
// Pointers cost something: each reader has to think about nil. So use a plain field
// where the zero value can only mean "not set". Here that is true for Paper and
// Copies. A margin of 0 is real, because it prints a photo up to the edge.
//
// TODO:
//  1. Fill in the rest of Defaults, and write Photo.
//  2. Write Apply.
//
// Done when:
//
//   - Defaults returns Settings for paper A4, 1 copy, a margin of 10 mm, printed on
//     both sides.
//   - Photo sets a margin of 0 and one side only, and leaves the paper and the
//     copies unset.
//   - Apply returns new Settings: what job sets, and the value of base for the rest.
//     What neither of them sets stays unset.
//   - Changing one result never changes other Settings, not even through MarginMM
//     or Duplex.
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
		if s.MarginMM != nil {
			merged.MarginMM = new(*s.MarginMM)
		}
		if s.Duplex != nil {
			merged.Duplex = new(*s.Duplex)
		}
	}
	return merged
}

// A package manifest lists the packages of a module and says who may import
// each one: anyone, only code in the same module, or nobody. Parse reads the
// word from the manifest file, and ImportableBy answers the question for a
// build tool.
//
// A manifest entry that forgets to say anything, or misspells the word,
// should keep the package closed. Today it does the opposite: an idea from
// an earlier chapter is wrong in this code.
//
// Done when:
//
//   - Parse turns "public", "internal" and "private" into the Visibility
//     constants Public, Internal and Private.
//   - ImportableBy(sameModule bool) on a Package allows everyone for Public,
//     only the same module for Internal and nobody for Private.
//   - A Package with no visibility set, or one parsed from any other word, is
//     importable by no one.
package visibility

type Visibility int

const (
	_ Visibility = iota // burn 0 so that an unset Visibility means nothing
	Public
	Internal
	Private
)

// Parse turns a manifest word into a Visibility.
func Parse(word string) Visibility {
	switch word {
	case "public":
		return Public
	case "internal":
		return Internal
	case "private":
		return Private
	}
	return 0
}

type Package struct {
	Path string
	Vis  Visibility
}

// ImportableBy reports whether code may import p. sameModule says whether
// the importing code is in the same module as p.
func (p Package) ImportableBy(sameModule bool) bool {
	switch p.Vis {
	case Public:
		return true
	case Internal:
		return sameModule
	}
	return false
}

package visibility

import "testing"

func TestImportableBy(t *testing.T) {
	tests := []struct {
		name       string
		word       string
		sameModule bool
		want       bool
	}{
		{"public, same module", "public", true, true},
		{"public, other module", "public", false, true},
		{"internal, same module", "internal", true, true},
		{"internal, other module", "internal", false, false},
		{"private, same module", "private", true, false},
		{"private, other module", "private", false, false},
		{"empty word, same module", "", true, false},
		{"empty word, other module", "", false, false},
		{"misspelt word", "pubic", true, false},
		{"wrong case", "Public", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Package{Path: "example.com/app/store", Vis: Parse(tt.word)}
			if got := p.ImportableBy(tt.sameModule); got != tt.want {
				t.Errorf("package parsed from %q: ImportableBy(%v) = %v, want %v",
					tt.word, tt.sameModule, got, tt.want)
			}
		})
	}
}

func TestUnsetPackage(t *testing.T) {
	var p Package
	for _, same := range []bool{true, false} {
		if p.ImportableBy(same) {
			t.Errorf("Package{} with no visibility: ImportableBy(%v) = true, want false", same)
		}
	}
}

func TestNamedConstants(t *testing.T) {
	if Parse("public") != Public || Parse("internal") != Internal || Parse("private") != Private {
		t.Errorf("Parse returned %d, %d, %d for public, internal, private; want Public, Internal, Private",
			Parse("public"), Parse("internal"), Parse("private"))
	}
	if Public == Internal || Internal == Private || Public == Private {
		t.Errorf("Public, Internal and Private are not three different values")
	}
}

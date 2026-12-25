//go:build stage2

// Stage 2 of 2. A document has its schemas in one place, components.schemas, each with a name,
// and the others refer to them: {"$ref": "#/components/schemas/Stay"}, in Schema.Ref.
// Write Package(name string, document []byte) ([]byte, error). It returns a Go file for the
// package name with one type for each of these schemas, and where a $ref stands, the type has
// that name. car-park becomes CarPark, as for a field.
//
//   - The first line is a comment that begins with "// Code generated" and ends with
//     "DO NOT EDIT.", so that tools and people leave the file alone.
//   - The file looks as gofmt prints it, and the same document gives the same file.
//   - A $ref to a schema that is not there is an error with its name, and so is a schema that
//     TypeOf refuses. A $ref to another place, such as #/components/responses/Stay, is an error
//     even if there is a schema Stay. A document that is not JSON is an error, too.

package stagedtypes

import (
	"bytes"
	"go/format"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
	"testing"
)

// townAPI is the document of the town. field is one more property of a Stay, and required adds
// its name to the required ones.
func townAPI(field, required string) string {
	return `{
	"openapi": "3.1.0",
	"info": {"title": "Car parks", "version": "1.0.0"},
	"paths": {},
	"components": {"schemas": {
		"Stay": {
			"type": "object", "required": ["plate", "park"` + required + `],
			"properties": {"plate": {"type": "string"}, "park": {"$ref": "#/components/schemas/car-park"}` + field + `}
		},
		"car-park": {
			"type": "object", "required": ["name", "levels"],
			"properties": {
				"name": {"type": "string"},
				"levels": {"type": "array", "items": {"$ref": "#/components/schemas/Level"}},
				"when-full": {"$ref": "#/components/schemas/car-park"}
			}
		},
		"Level": {"type": "object", "required": ["free"], "properties": {"free": {"type": "integer"}}},
		"Plates": {"type": "array", "items": {"type": "string"}},
		"Hours": {"type": "number"}
	}}
}`
}

var townToday = townAPI(`, "minutes": {"type": "integer"}`, `, "minutes"`)

func mustPackage(t *testing.T, document string) string {
	t.Helper()
	file, err := Package("town", []byte(document))
	if err != nil {
		t.Fatalf("Package: %v", err)
	}
	return string(file)
}

const townProgram = `package town

var level = Level{Free: 12}
var harbour = CarPark{Name: "Harbour", Levels: []Level{level}}
var stay = Stay{Plate: "B 1234", Park: harbour, Minutes: 90}
var plates = Plates{stay.Plate}
var hours Hours = 1.5
`

func TestStage2ProgramUsesTheTypes(t *testing.T) {
	file := mustPackage(t, townToday)
	if errs, _ := compileFiles(t, file, townProgram); len(errs) > 0 {
		t.Errorf("Package returned\n%s\nand a program that uses these types does not compile: %v", file, errs[0])
	}
}

func TestStage2NameOfThePackage(t *testing.T) {
	for _, name := range []string{"town", "parking"} {
		file, err := Package(name, []byte(townToday))
		if err != nil {
			t.Fatalf("Package(%q): %v", name, err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), "types.go", file, parser.PackageClauseOnly)
		if err != nil {
			t.Fatalf("Package(%q) returned no Go file: %v\n%s", name, err, file)
		}
		if f.Name.Name != name {
			t.Errorf("Package(%q) returned a file for the package %s", name, f.Name.Name)
		}
	}
}

func TestStage2FileForPeopleAndTools(t *testing.T) {
	file := mustPackage(t, townToday)
	first, _, _ := strings.Cut(file, "\n")
	if !regexp.MustCompile(`^// Code generated .*DO NOT EDIT\.$`).MatchString(first) {
		t.Errorf("the first line is %q, want // Code generated ... DO NOT EDIT.", first)
	}
	if want, err := format.Source([]byte(file)); err != nil {
		t.Errorf("gofmt cannot read the file: %v\n%s", err, file)
	} else if !bytes.Equal(want, []byte(file)) {
		t.Errorf("Package returned\n%s\nand gofmt prints it as\n%s", file, want)
	}
	for range 20 {
		if again := mustPackage(t, townToday); again != file {
			t.Fatalf("the same document gave\n%s\nand then\n%s", file, again)
		}
	}
}

func TestStage2Errors(t *testing.T) {
	for _, tt := range []struct{ name, document, says string }{
		{"a $ref to nothing", `{"components": {"schemas": {"Stay": {"type": "array", "items": {"$ref": "#/components/schemas/Ticket"}}}}}`, "Ticket"},
		{"a $ref to another place", `{"components": {
			"schemas": {"Stay": {"type": "string"}, "Payment": {"type": "array", "items": {"$ref": "#/components/responses/Stay"}}},
			"responses": {"Stay": {"description": "a car that stands there"}}
		}}`, "Stay"},
		{"a schema without a type", `{"components": {"schemas": {"Stay": {"type": "string"}, "Payment": {}}}}`, "Payment"},
		{"half of a document", townToday[:200], ""},
	} {
		file, err := Package("town", []byte(tt.document))
		if err == nil {
			t.Errorf("%s: no error, want one, and the file is\n%s", tt.name, file)
		} else if !strings.Contains(err.Error(), tt.says) {
			t.Errorf("%s: the error is %q, want the name %s in it", tt.name, err, tt.says)
		}
	}
}

// This is what the generator is for: the town changes its API, and nobody tells you.
func TestStage2CompilerShowsTheChange(t *testing.T) {
	nextYear := mustPackage(t, townAPI(`, "until": {"type": "string"}`, `, "until"`))
	errs, _ := compileFiles(t, nextYear, townProgram)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "Minutes") {
		t.Errorf("a Stay has no minutes any more, and the compiler says %v, want one error about Minutes\n%s", errs, nextYear)
	}
}

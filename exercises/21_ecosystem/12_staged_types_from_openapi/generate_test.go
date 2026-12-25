package stagedtypes

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/jsonschema-go/jsonschema"
)

func readTestSchema(t *testing.T, schema string) *jsonschema.Schema {
	t.Helper()
	var s jsonschema.Schema
	if err := json.Unmarshal([]byte(schema), &s); err != nil {
		t.Fatalf("%s: %v", schema, err)
	}
	return &s
}

// reflectGenerated makes a real type from the code that TypeOf returns.
func reflectGenerated(t *testing.T, schema string) reflect.Type {
	t.Helper()
	code, err := TypeOf(readTestSchema(t, schema))
	if err != nil {
		t.Fatalf("TypeOf(%s): %v", schema, err)
	}
	errs, pkg := compileFiles(t, "package p\n\ntype T "+code+"\n")
	if len(errs) > 0 {
		t.Fatalf("TypeOf(%s) returned\n%s\nand Go does not take it as a type: %v", schema, code, errs[0])
	}
	typ, err := reflectTypeOf(pkg.Scope().Lookup("T").Type())
	if err != nil {
		t.Fatalf("TypeOf(%s) returned\n%s\n%v", schema, code, err)
	}
	return typ
}

// compileFiles checks files as the compiler does, all as one package.
func compileFiles(t *testing.T, files ...string) ([]error, *types.Package) {
	t.Helper()
	fset := token.NewFileSet()
	var parsed []*ast.File
	for i, text := range files {
		f, err := parser.ParseFile(fset, fmt.Sprintf("file%d.go", i+1), text, parser.SkipObjectResolution)
		if err != nil {
			return []error{err}, nil
		}
		parsed = append(parsed, f)
	}
	var errs []error
	config := types.Config{Error: func(err error) { errs = append(errs, err) }}
	pkg, _ := config.Check("p", fset, parsed, nil) // the error is the first of errs
	return errs, pkg
}

// reflectTypeOf turns a type of go/types into one that a running program can use.
func reflectTypeOf(typ types.Type) (reflect.Type, error) {
	switch u := typ.Underlying().(type) {
	case *types.Basic:
		for _, r := range []reflect.Type{
			reflect.TypeFor[string](), reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[int64](), reflect.TypeFor[float64](),
		} {
			if u.Name() == r.String() {
				return r, nil
			}
		}
	case *types.Slice:
		item, err := reflectTypeOf(u.Elem())
		if err != nil {
			return nil, err
		}
		return reflect.SliceOf(item), nil
	case *types.Pointer:
		to, err := reflectTypeOf(u.Elem())
		if err != nil {
			return nil, err
		}
		return reflect.PointerTo(to), nil
	case *types.Struct:
		var fields []reflect.StructField
		for i := range u.NumFields() {
			f := u.Field(i)
			if !f.Exported() {
				return nil, fmt.Errorf("encoding/json does not see the field %s, which is not exported", f.Name())
			}
			inner, err := reflectTypeOf(f.Type())
			if err != nil {
				return nil, err
			}
			fields = append(fields, reflect.StructField{Name: f.Name(), Type: inner, Tag: reflect.StructTag(u.Tag(i))})
		}
		return reflect.StructOf(fields), nil
	}
	return nil, fmt.Errorf("%s says too little about the JSON, or something else than the schema", typ.Underlying())
}

// wantFit reads value into the generated type and wants the same JSON back.
func wantFit(t *testing.T, schema, value string) {
	t.Helper()
	typ := reflectGenerated(t, schema)
	v := reflect.New(typ)
	if err := json.Unmarshal([]byte(value), v.Interface()); err != nil {
		t.Errorf("schema %s\ntype %s\n%s fits the schema and not the type: %v", schema, typ, value, err)
		return
	}
	out, err := json.Marshal(v.Interface())
	if err != nil {
		t.Fatal(err)
	}
	var before, after any
	if json.Unmarshal([]byte(value), &before) != nil || json.Unmarshal(out, &after) != nil {
		t.Fatalf("%s or %s is not JSON", value, out)
	}
	if !cmp.Equal(before, after) {
		t.Errorf("schema %s\ntype %s\n%s went in, and %s came out", schema, typ, value, out)
	}
}

func wantNoFit(t *testing.T, schema, value string) {
	t.Helper()
	typ := reflectGenerated(t, schema)
	if json.Unmarshal([]byte(value), reflect.New(typ).Interface()) == nil {
		t.Errorf("schema %s\ntype %s\n%s does not fit the schema, and goes into the type", schema, typ, value)
	}
}

func TestSingleValues(t *testing.T) {
	wantFit(t, `{"type": "integer"}`, `30`)
	wantFit(t, `{"type": "number"}`, `2.5`)
	wantFit(t, `{"type": "string"}`, `"Harbour"`)
	wantFit(t, `{"type": "boolean"}`, `true`)
	wantNoFit(t, `{"type": "integer"}`, `2.5`)
	wantNoFit(t, `{"type": "integer"}`, `"30"`)
	wantNoFit(t, `{"type": "string"}`, `30`)
	if got, err := TypeOf(readTestSchema(t, `{"type": "integer"}`)); got != "int" || err != nil {
		t.Errorf("TypeOf an integer = %q, %v, want \"int\"", got, err)
	}
}

func TestArrays(t *testing.T) {
	wantFit(t, `{"type": "array", "items": {"type": "integer"}}`, `[5, 0, 30]`)
	wantFit(t, `{"type": "array", "items": {"type": "array", "items": {"type": "string"}}}`, `[["A1"], []]`)
	wantNoFit(t, `{"type": "array", "items": {"type": "integer"}}`, `["5"]`)
}

const carParkSchema = `{
	"type": "object",
	"required": ["name", "open", "address"],
	"properties": {
		"name": {"type": "string"},
		"open": {"type": "boolean"},
		"free-places": {"type": "integer"},
		"price_per_hour": {"type": "number"},
		"floors": {"type": "array", "items": {"type": "string"}},
		"address": {
			"type": "object",
			"required": ["street"],
			"properties": {"street": {"type": "string"}, "houseNumber": {"type": "string"}}
		}
	}
}`

func TestObjects(t *testing.T) {
	wantFit(t, carParkSchema, `{"name": "Harbour", "open": true, "address": {"street": "Pier"}}`)
	wantFit(t, carParkSchema, `{
		"name": "Harbour", "open": true, "free-places": 12, "price_per_hour": 1.5, "floors": ["A", "B"],
		"address": {"street": "Pier", "houseNumber": "4"}
	}`)
	wantNoFit(t, carParkSchema, `{"name": "Harbour", "open": true, "free-places": "12", "address": {"street": "Pier"}}`)
	inner := reflectGenerated(t, `{"type": "object", "properties": {"houseNumber": {"type": "string"}}}`)
	if _, ok := inner.FieldByName("HouseNumber"); !ok {
		t.Errorf("the type has no field HouseNumber for the property houseNumber:\n%s", inner)
	}
	typ := reflectGenerated(t, carParkSchema)
	for _, name := range []string{"Name", "Open", "FreePlaces", "PricePerHour", "Floors", "Address"} {
		if _, ok := typ.FieldByName(name); !ok {
			t.Errorf("the type has no field %s:\n%s", name, typ)
		}
	}
}

func TestZeroIsNotMissing(t *testing.T) {
	wantFit(t, carParkSchema, `{
		"name": "", "open": false, "free-places": 0, "price_per_hour": 0, "floors": [],
		"address": {"street": "", "houseNumber": ""}
	}`)
	wantFit(t, `{"type": "object", "properties": {"free": {"type": "boolean"}}}`, `{"free": false}`)
	wantFit(t, `{"type": "object", "properties": {"free": {"type": "boolean"}}}`, `{}`)
}

func TestRulesThatNoTypeCanSay(t *testing.T) {
	wantFit(t, `{"type": "integer", "minimum": 0, "maximum": 500, "description": "Places"}`, `501`)
	wantFit(t, `{"type": "string", "enum": ["car", "van"]}`, `"car"`)
}

func TestOtherSchemas(t *testing.T) {
	for _, unknown := range []string{
		`{}`, `{"type": "null"}`, `{"type": ["string", "null"]}`, `{"anyOf": [{"type": "string"}, {"type": "integer"}]}`,
	} {
		for _, form := range []string{
			`%s`,
			`{"type": "array", "items": %s}`,
			`{"type": "object", "properties": {"height": %s}}`,
			`{"type": "object", "required": ["height"], "properties": {"height": %s}}`,
		} {
			schema := fmt.Sprintf(form, unknown)
			if got, err := TypeOf(readTestSchema(t, schema)); err == nil {
				t.Errorf("TypeOf(%s) = %q and no error, want an error", schema, got)
			}
		}
	}
}

func TestSameTextEachTime(t *testing.T) {
	first, err := TypeOf(readTestSchema(t, carParkSchema))
	if err != nil {
		t.Fatal(err)
	}
	for range 20 {
		again, err := TypeOf(readTestSchema(t, carParkSchema))
		if err != nil {
			t.Fatal(err)
		}
		if again != first {
			t.Fatalf("the same schema gave\n%s\nand then\n%s", first, again)
		}
	}
}

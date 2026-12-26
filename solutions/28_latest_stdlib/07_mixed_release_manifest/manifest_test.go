package manifest

import (
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
	"uuid"
)

func decode(t *testing.T, data []byte) Manifest {
	t.Helper()
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("output is not a manifest: %v\n%s", err, data)
	}
	return m
}

func TestBuild(t *testing.T) {
	data, err := Build([]string{"api:v1.2", "", "registry.example.com:5000/team/worker", "registry.example.com:5000/team/worker:v1"})
	if err != nil {
		t.Fatalf("Build = %v, want no error", err)
	}
	if !strings.Contains(string(data), `"skipped":[]`) {
		t.Errorf("an empty Skipped should marshal as []:\n%s", data)
	}
	m := decode(t, data)
	if m.ID == uuid.Nil() || m.ID[6]>>4 != 7 {
		t.Errorf("ID = %s, want a version 7 UUID", m.ID)
	}
	want := []Image{{"api", "v1.2"}, {"registry.example.com:5000/team/worker", "latest"}, {"registry.example.com:5000/team/worker", "v1"}}
	if len(m.Images) != len(want) {
		t.Fatalf("Images = %v, want %v", m.Images, want)
	}
	for i := range want {
		if m.Images[i] != want[i] {
			t.Errorf("Images[%d] = %+v, want %+v", i, m.Images[i], want[i])
		}
	}
}

func TestBuildSkips(t *testing.T) {
	data, err := Build([]string{"api:v1", "not an image", "web"})
	if !errors.Is(err, ErrSkipped) {
		t.Errorf("Build error = %v, want one wrapping ErrSkipped", err)
	}
	m := decode(t, data)
	if len(m.Images) != 2 || len(m.Skipped) != 1 || m.Skipped[0] != "not an image" {
		t.Errorf("Build = %+v; want 2 images and the bad line in Skipped", m)
	}
}

func TestBuildIDsAreOrdered(t *testing.T) {
	first, _ := Build([]string{"api"})
	second, _ := Build([]string{"api"})
	if decode(t, first).ID.Compare(decode(t, second).ID) >= 0 {
		t.Error("a later manifest has a smaller ID, want IDs that sort in creation order")
	}
}

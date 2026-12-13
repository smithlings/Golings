package releases

import (
	"maps"
	"strings"
	"testing"
)

const input = `[
	{"tag_name": "v1.3.0-rc1", "draft": true, "assets": [
		{"name": "app_linux.tar.gz", "download_count": 5}
	]},
	{"tag_name": "v1.2.0", "draft": false, "assets": [
		{"name": "app_linux.tar.gz", "download_count": 120},
		{"name": "app_darwin.tar.gz", "download_count": 80},
		{"name": "checksums.txt", "download_count": 300}
	]},
	{"tag_name": "v1.1.0", "draft": false, "assets": [
		{"name": "app_linux.tar.gz", "download_count": 41}
	]}
]`

func TestDownloads(t *testing.T) {
	got, err := Downloads(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Downloads returned %v", err)
	}
	want := map[string]int{"v1.2.0": 200, "v1.1.0": 41}
	if !maps.Equal(got, want) {
		t.Errorf("Downloads = %v, want %v (no drafts, only .tar.gz assets)", got, want)
	}
}

func TestDownloadsErrors(t *testing.T) {
	for _, bad := range []string{`[{"tag_name": 1}]`, `[{"tag_name": "v1"`, `{}`} {
		if got, err := Downloads(strings.NewReader(bad)); err == nil {
			t.Errorf("Downloads(%s) = %v, nil; want an error", bad, got)
		}
	}
}

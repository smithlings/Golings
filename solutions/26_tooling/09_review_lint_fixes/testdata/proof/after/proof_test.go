package proof

import (
	"bytes"
	"encoding/base64"
	"image"
	"strings"
	"testing"

	after "github.com/smithlings/golings/solutions/26_tooling/09_review_lint_fixes/testdata/after"
)

// png is an image of 1 by 1. Neither this package nor what it imports has image/png.
const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func photo(t *testing.T) *bytes.Reader {
	data, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(data)
}

func TestScreenshotsAreRefused(t *testing.T) {
	if _, _, err := after.PhotoSize(photo(t)); err == nil || !strings.Contains(err.Error(), image.ErrFormat.Error()) {
		t.Errorf("after: %v, want an unknown format", err)
	}
}

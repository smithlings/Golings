package proof

import (
	"bytes"
	"encoding/base64"
	"testing"

	before "github.com/smithlings/golings/solutions/26_tooling/09_review_lint_fixes/testdata/before"
)

// png is an image of 1 by 1. The package before still imports image/png.
const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func photo(t *testing.T) *bytes.Reader {
	data, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(data)
}

func TestScreenshotsWereRead(t *testing.T) {
	if w, h, err := before.PhotoSize(photo(t)); w != 1 || h != 1 || err != nil {
		t.Errorf("before: %d, %d, %v, want 1, 1", w, h, err)
	}
}

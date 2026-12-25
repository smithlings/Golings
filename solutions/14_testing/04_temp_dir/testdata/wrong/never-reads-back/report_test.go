// Wrong: cleans up, but no longer looks at what Write produced.

package report

import "testing"

func TestWrite(t *testing.T) {
	if _, err := Write(t.TempDir(), []string{"sku,qty", "A-1,4"}); err != nil {
		t.Fatalf("Write: %v", err)
	}
}

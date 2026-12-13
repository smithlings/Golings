package dimensions

import "testing"

func TestParseDimensions(t *testing.T) {
	w, h, err := ParseDimensions("1920x1080")
	if err != nil || w != 1920 || h != 1080 {
		t.Errorf(`ParseDimensions("1920x1080") = %d, %d, %v; want 1920, 1080, nil`, w, h, err)
	}
	for _, bad := range []string{"1920", "widexhigh", "1920xtall"} {
		if _, _, err := ParseDimensions(bad); err == nil {
			t.Errorf("ParseDimensions(%q) returned no error", bad)
		}
	}
	w, h, err = ParseDimensions("800x")
	if err != nil || w != 800 || h != 0 {
		t.Errorf(`ParseDimensions("800x") = %d, %d, %v; want 800, 0, nil (an empty side stays zero)`, w, h, err)
	}
}

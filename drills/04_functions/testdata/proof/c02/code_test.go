package c02

import "testing"

func TestArtist(t *testing.T) {
	for line, want := range map[string]string{
		"Beyoncé - Déjà Vu":   "Beyoncé",
		"Кино - Группа крови": "Кино",
		"🎺 - Solo":            "🎺",
	} {
		if got := Artist(line); got != want {
			t.Errorf("Artist(%q) = %q, want %q", line, got, want)
		}
	}
}

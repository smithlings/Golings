package feedentries

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// site is what the program for the site reads.
type site struct {
	Title   string   `json:"title"`
	Text    string   `json:"text"`
	Tags    []string `json:"tags"`
	Minutes int      `json:"minutes"`
}

func words(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }

func label(t *testing.T, entry string) (site, string) {
	t.Helper()
	short := entry
	if len(short) > 90 {
		short = short[:40] + " ... " + short[len(short)-40:]
	}
	out, err := Label([]byte(entry))
	if err != nil {
		t.Fatalf("Label(%s) returned the error %v", short, err)
	}
	var s site
	if err := json.Unmarshal(out, &s); err != nil {
		t.Fatalf("Label(%s) returned %q, and the site cannot read it: %v", short, out, err)
	}
	return s, short
}

func TestMinutes(t *testing.T) {
	for _, tt := range []struct{ words, minutes int }{{1, 1}, {200, 1}, {201, 2}, {2000, 10}, {0, 0}} {
		text := words(tt.words)
		s, _ := label(t, fmt.Sprintf(`{"title": "Rain", "text": %q, "tags": ["news", "weather"], "minutes": 77}`, text))
		if s.Minutes != tt.minutes {
			t.Errorf("a text of %d words: minutes = %d, want %d", tt.words, s.Minutes, tt.minutes)
		}
		if s.Title != "Rain" || s.Text != text || !slices.Equal(s.Tags, []string{"news", "weather"}) {
			t.Errorf("a text of %d words: title, text or tags changed. title = %q, %d bytes of text, tags = %q", tt.words, s.Title, len(s.Text), s.Tags)
		}
	}
}

func TestParagraphs(t *testing.T) {
	text := strings.Repeat("one two\n\nthree\t", 67)
	if s, _ := label(t, fmt.Sprintf(`{"title": "Rain", "text": %q}`, text)); s.Minutes != 2 || s.Text != text {
		t.Errorf("201 words in many paragraphs: minutes = %d, want 2; the text is the same: %v", s.Minutes, s.Text == text)
	}
}

func TestNoTags(t *testing.T) {
	for _, rest := range []string{``, `, "tags": null`, `, "tags": []`} {
		for _, n := range []int{5, 2001} {
			s, short := label(t, fmt.Sprintf(`{"title": "Rain", "text": %q%s}`, words(n), rest))
			var want []string
			if n > 2000 {
				want = []string{"long"}
			}
			if !slices.Equal(s.Tags, want) {
				t.Errorf("Label(%s): tags = %q, want %q", short, s.Tags, want)
			}
		}
	}
}

func TestNoText(t *testing.T) {
	for _, entry := range []string{`{"title": "Rain", "tags": ["photo"]}`, `{"title": "Rain", "text": null, "tags": ["photo"]}`} {
		if s, short := label(t, entry); s.Text != "" || s.Minutes != 0 || !slices.Equal(s.Tags, []string{"photo"}) {
			t.Errorf("Label(%s): text = %q, minutes = %d, tags = %q; want no text, 0 and [photo]", short, s.Text, s.Minutes, s.Tags)
		}
	}
}

func TestLongOnce(t *testing.T) {
	for _, tags := range []string{`["news"]`, `["news", "long"]`} {
		s, short := label(t, fmt.Sprintf(`{"title": "Rain", "text": %q, "tags": %s}`, words(2001), tags))
		if !slices.Equal(s.Tags, []string{"news", "long"}) || s.Minutes != 11 {
			t.Errorf("Label(%s): tags = %q, minutes = %d; want [news long] and 11", short, s.Tags, s.Minutes)
		}
	}
}

func TestBadEntries(t *testing.T) {
	for _, entry := range []string{
		`{"text": "It rains.", "tags": []}`,
		`{"title": "", "text": "It rains.", "tags": []}`,
		`{"title": 7, "text": "It rains.", "tags": []}`,
		`{"title": "Rain", "text": ["It rains."], "tags": []}`,
		`{"title": "Rain", "text": "It rains.", "tags": "news"}`,
		`{"title": "Rain", "text": "It rains.", "tags": ["news", 7]}`,
		`["Rain"]`,
		`{"title": "Rain", `,
		``,
	} {
		if out, err := Label([]byte(entry)); err == nil {
			t.Errorf("Label(%s) = %s and no error, want an error", entry, out)
		}
	}
}

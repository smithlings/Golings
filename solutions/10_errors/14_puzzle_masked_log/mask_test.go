package maskedlog

import (
	"errors"
	"io"
	"strings"
	"testing"
)

const (
	key  = "s3cret"
	text = "pay with s3cret, not s3s3cret or s3cre"
	want = "pay with ***, not s3*** or s3cre"
)

// send writes the pieces one after the other, closes the Masker and returns what
// arrived. Like many callers, it uses one buffer for all pieces.
func send(t *testing.T, key string, pieces ...string) string {
	t.Helper()
	var arrived strings.Builder
	m := New(&arrived, key)
	buffer := make([]byte, 0, 1000)
	for _, piece := range pieces {
		buffer = append(buffer[:0], piece...)
		n, err := m.Write(buffer)
		if n != len(piece) || err != nil {
			t.Fatalf("Write of %q = %d, %v; want %d and no error", piece, n, err, len(piece))
		}
		if string(buffer) != piece {
			t.Fatalf("Write changed the caller's bytes from %q to %q", piece, buffer)
		}
		// The buffer is the caller's again. Something else gets written there.
		for i := range buffer {
			buffer[i] = '#'
		}
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close = %v, want no error", err)
	}
	return arrived.String()
}

func TestOnePiece(t *testing.T) {
	for _, tt := range []struct{ key, text, want string }{
		{key, "nothing to hide\n", "nothing to hide\n"},
		{key, "s3cret", "***"},
		{key, "s3crets3cret", "******"},
		{key, "", ""},
	} {
		if got := send(t, tt.key, tt.text); got != tt.want {
			t.Errorf("with the key %q, %q arrives as %q; want %q", tt.key, tt.text, got, tt.want)
		}
	}
}

func TestTwoPieces(t *testing.T) {
	if got := send(t, key, "pay with s3c", "ret now"); got != "pay with *** now" {
		t.Errorf(`"pay with s3c" and "ret now" arrive as %q; want "pay with *** now"`, got)
	}
	if got := send(t, key, "pay with s3c", "ups"); got != "pay with s3cups" {
		t.Errorf(`"pay with s3c" and "ups" arrive as %q; want "pay with s3cups"`, got)
	}
}

func TestTheLogEndsEarly(t *testing.T) {
	if got := send(t, key, "pay with ", "s3cre"); got != "pay with s3cre" {
		t.Errorf(`"pay with " and "s3cre" arrive as %q; want "pay with s3cre"`, got)
	}
}

func TestEveryCut(t *testing.T) {
	everyCut(t, key, text, want)
	everyCut(t, "nana", "nannana banananan", "nan*** ba***nan")
}

func everyCut(t *testing.T, key, text, want string) {
	t.Helper()
	for i := range len(text) + 1 {
		for j := i; j <= len(text); j++ {
			if got := send(t, key, text[:i], text[i:j], text[j:]); got != want {
				t.Fatalf("the pieces %q, %q and %q arrive as\n%q\nwant\n%q", text[:i], text[i:j], text[j:], got, want)
			}
		}
	}
}

func TestOneByteAtATime(t *testing.T) {
	for _, tt := range []struct{ key, text string }{
		{key, text},
		{"aab", "aaab aab ab aaaab"},
		{"nana", "banananana nan"},
		{"nana", "nannana"},
		{"x", "taxi xx"},
	} {
		want := strings.ReplaceAll(tt.text, tt.key, "***")
		if got := send(t, tt.key, strings.Split(tt.text, "")...); got != want {
			t.Errorf("with the key %q, the single letters of %q arrive as %q; want %q", tt.key, tt.text, got, want)
		}
	}
}

// watch writes the pieces and checks after each one that less than limit bytes are
// still behind.
func watch(t *testing.T, key string, limit int, pieces ...string) {
	t.Helper()
	var arrived strings.Builder
	m := New(&arrived, key)
	written := ""
	for _, piece := range pieces {
		if _, err := io.WriteString(m, piece); err != nil {
			t.Fatal(err)
		}
		written += piece
		masked := written
		if key != "" {
			masked = strings.ReplaceAll(written, key, "***")
		}
		if behind := len(masked) - arrived.Len(); behind >= limit {
			t.Fatalf("with the key %q, after %q the last %d bytes have not arrived; want fewer than %d", key, short(written), behind, limit)
		}
	}
}

func short(s string) string {
	if len(s) > 60 {
		return "..." + s[len(s)-60:]
	}
	return s
}

// People watch the log live, so nothing may stay behind for long.
func TestNothingStaysBehind(t *testing.T) {
	watch(t, key, len(key), "the door ", "is open", " and s3", "ven people s", strings.Repeat("wait ", 1000), "\n", "s3cre")
	watch(t, key, len(key), "pay with s3cret now", " and s3", "cret", " again, then close the door\n", "s3cret", "good night")
}

var errFull = errors.New("disk is full")

// disk keeps what arrives, except in the call of Write with the number refuse. There it
// has no room, and after that it works again. With more, it refuses so many further calls.
type disk struct {
	got                strings.Builder
	call, refuse, more int
}

func (d *disk) Write(p []byte) (int, error) {
	d.call++
	if d.call >= d.refuse && d.call <= d.refuse+d.more {
		return 0, errFull
	}
	return d.got.Write(p)
}

func TestErrors(t *testing.T) {
	pieces := []string{"the door ", "is open, s3cret is", " the key, not s3", "cre, and s3c", "ret too s3cre"}
	for refuse := 1; refuse <= 10 && !t.Failed(); refuse++ {
		d := &disk{refuse: refuse}
		m := New(d, key)
		// check wants the error from the call in which the disk was full, and no other.
		check := func(call string, before int, err error) {
			t.Helper()
			failed := before < refuse && d.call >= refuse
			if failed && !errors.Is(err, errFull) {
				t.Errorf("the disk was full once, during %s, and that returned %v; want %q", call, err, errFull)
			}
			if !failed && err != nil {
				t.Errorf("the disk had room during %s, and that returned the error %v", call, err)
			}
		}
		for _, piece := range pieces {
			before := d.call
			n, err := io.WriteString(m, piece)
			check("Write of \""+piece+"\"", before, err)
			if n < 0 || n > len(piece) {
				t.Errorf("Write of %q returned %d; the piece has %d bytes", piece, n, len(piece))
			}
		}
		worksAgain := d.call >= refuse
		before := d.call
		_, err := io.WriteString(m, " <- s3cret, good night")
		check("the last Write", before, err)
		before = d.call
		err = m.Close()
		check("Close", before, err)
		if got := d.got.String(); strings.Contains(got, key) {
			t.Errorf("the disk was full once, and the key arrived later: %q", got)
		} else if worksAgain && !strings.HasSuffix(got, " <- ***, good night") {
			t.Errorf("the disk was full once and then worked again. What arrived is %q; want the end of it to be %q", got, " <- ***, good night")
		}
	}
}

// Nothing has arrived, so Write must not say that it took care of everything.
func TestCountWithTheError(t *testing.T) {
	for _, key := range []string{key, ""} {
		for _, text := range []string{"nothing arrives", "x"} {
			if len(text) < len(key) {
				continue // a Masker may keep all of it back, and then nothing has failed yet
			}
			m := New(&disk{refuse: 1}, key)
			if n, err := io.WriteString(m, text); err == nil || n >= len(text) {
				t.Errorf("with the key %q, the disk was full and nothing arrived: Write(%q) returned %d and the error %v; want a number below %d and the error", key, text, n, err, len(text))
			}
		}
	}
}

// The text on both sides of a gap must not come together as the key.
func TestAroundTheGap(t *testing.T) {
	for _, pieces := range [][]string{
		{"s3c", "xyz", "ret", " end"},
		{"s3", "c+s3c", "ret end"},
		{"a s3cxyzret s3c", "xret"},
		{"s3cs", "3cret", "ret end of the line"},
		{"s3c12345", "ret45", " end of the line"},
		{"s3cs3c", "x y", "x y", "ret end"},
	} {
		for try := range 33 {
			refuse, more := 1+try/3, try%3
			d := &disk{refuse: refuse, more: more}
			m := New(d, key)
			for _, piece := range pieces {
				io.WriteString(m, piece)
			}
			m.Close()
			if strings.Contains(d.got.String(), key) {
				t.Fatalf("the pieces are %q, and the disk was full in calls %d to %d: %q arrived, with the key", pieces, refuse, refuse+more, d.got.String())
			}
		}
	}
}

func TestCloseTwice(t *testing.T) {
	var arrived strings.Builder
	m := New(&arrived, key)
	if _, err := io.WriteString(m, "it ends in s3cre"); err != nil {
		t.Fatal(err)
	}
	m.Close()
	m.Close()
	if got := arrived.String(); got != "it ends in s3cre" {
		t.Errorf("after two calls of Close, %q has arrived; want %q", got, "it ends in s3cre")
	}
}

func TestEmptyKey(t *testing.T) {
	if got := send(t, "", "no key", " at all"); got != "no key at all" {
		t.Errorf(`with an empty key, "no key" and " at all" arrive as %q; want "no key at all"`, got)
	}
	watch(t, "", 1, "no key", " at all")
}

//go:build stage4

// Stage 4 of 4. A service with a fault can send an answer that never ends.
// Add const MaxBody = 1 << 20 and var ErrTooLarge = errors.New("response too
// large"). Do now returns ErrTooLarge for a 2xx answer of more than MaxBody
// bytes, without reading the rest and without another attempt: the next
// answer would be just as long. An answer of exactly MaxBody bytes is fine.

package retryclient

import (
	"errors"
	"strings"
	"testing"
	"testing/synctest"
)

func TestResponseSize(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &service{t: t, answers: []answer{{status: 200, body: strings.Repeat("x", MaxBody)}}}
		s.do(newRequest(t, "GET", ""))
		if s.err != nil || len(s.body) != MaxBody {
			t.Errorf("an answer of MaxBody bytes: Do returned %d bytes and %v, want all %d and no error", len(s.body), s.err, MaxBody)
		}
	})
	for _, size := range []int{MaxBody + 1, 20 * MaxBody} {
		synctest.Test(t, func(t *testing.T) {
			long := answer{status: 200, body: strings.Repeat("x", size)}
			s := &service{t: t, answers: []answer{long, long, long, long}}
			s.do(newRequest(t, "GET", ""))
			if !errors.Is(s.err, ErrTooLarge) {
				t.Errorf("an answer of %d bytes: Do returned %d bytes and the error %v, want ErrTooLarge", size, len(s.body), s.err)
			}
			if len(s.sent) != 1 {
				t.Errorf("a request with an answer that is too long was sent %d times, want once: the next one is just as long", len(s.sent))
			}
			if s.read > 2*MaxBody*len(s.sent) {
				t.Errorf("Do read %d bytes of an answer of %d, want it to stop soon after %d", s.read, size, MaxBody)
			}
		})
	}
}

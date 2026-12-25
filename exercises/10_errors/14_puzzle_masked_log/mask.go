// I AM NOT DONE

// A key must never appear in the log, however the text is cut into pieces on its way.
//
// A shop sends its log to a company that searches it for problems. Now and then a
// library writes the secret key of the payment service into it. Everything goes
// through a Masker, which writes "***" in place of the key.
//
// Nobody knows how the log arrives. A library may write a whole page at once, or
// half a word. The log never ends while the shop is open, and people watch it live.
//
// Several solutions are good. Fill in PREDICT.md first. The tests come in the order
// in which the parts are usually solved, so look at the first one that fails.
// After a panic, the tests below it have not run.
//
// Done when: New(w, key) returns a Masker for w, and
//
//   - what arrives at w is the text with "***" for each key. That is what
//     strings.ReplaceAll would make of the whole text, for every way to cut it. A key
//     never contains a star.
//   - text does not stay behind. Between two calls of Write, the Masker keeps back
//     fewer bytes than the key has.
//   - Close sends what is left. It does not close w. Nobody writes after it, but
//     somebody may call Close again, and that sends nothing more.
//   - Write keeps the promises in the documentation of io.Writer, which include what
//     it may do with p.
//   - when w returns an error, the call of Write or Close in which that happened
//     returns it. Some of the text may be lost then, and what is around the gap must not
//     become the key; the Masker may write a mark there. w may work again later, and what is
//     written after that arrives, without the key. When w returns an error, nothing of that
//     piece has arrived.
//   - with an empty key, nothing is masked and none of the text is kept back.
package maskedlog

import (
	"bytes"
	"io"
)

// Masker passes text on to a writer, without the key.
type Masker struct {
	w   io.Writer
	key []byte
}

func New(w io.Writer, key string) *Masker {
	return &Masker{w: w, key: []byte(key)}
}

func (m *Masker) Write(p []byte) (int, error) {
	return m.w.Write(bytes.ReplaceAll(p, m.key, []byte("***")))
}

func (m *Masker) Close() error {
	return nil
}

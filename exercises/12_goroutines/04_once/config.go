// I AM NOT DONE

// Some work should happen once, on first use, however many goroutines ask
// for it. Parsing a config file or opening a client are common examples.
//
// sync.Once runs a function on the first call to Do, and every later or
// concurrent call waits for that run and then skips it:
//
//	type Client struct {
//		once sync.Once
//		conn net.Conn
//	}
//
//	func (c *Client) Conn() net.Conn {
//		c.once.Do(func() { c.conn = dial() })
//		return c.conn
//	}
//
// sync.OnceValue is the shorter form for a function that returns a
// result: given a func() T, it returns another func() T that runs the
// original once and hands every caller the same value. sync.OnceValues
// does the same for a function returning (T, error).
//
// Ask yourself: What happens to the other callers while the first call is still
// running?
//
// Done when: Config returns the settings to every caller, and the settings are
// loaded only once, even when many request handlers call Config at the same
// time.
package once

var loads int // how many times the file was read, checked by the test

func loadConfig() map[string]string {
	loads++
	return map[string]string{"region": "eu-west-1", "log_level": "info"}
}

// Config returns the service settings.
var Config = func() map[string]string {
	return loadConfig()
}

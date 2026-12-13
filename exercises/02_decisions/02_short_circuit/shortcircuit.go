// I AM NOT DONE

// && and || stop as soon as the answer is known. In a && b, b is never
// evaluated when a is false. In a || b, b is skipped when a is true. So
// the order of conditions matters: put the guard first and the thing it
// protects after it.
//
//	if user != nil && user.Admin { ... } // safe: user.Admin only read when user != nil
//
// Reading a field through a nil pointer panics, so a nil check placed
// after the dereference is too late.
//
// TODO:
//  1. Run the exercise and read the panic.
//  2. Reorder the conditions in UsesTLS so that a nil *Config or a nil
//     TLS field returns false instead of panicking.
package shortcircuit

type TLS struct {
	CertFile string
}

type Config struct {
	Addr string
	TLS  *TLS
}

// UsesTLS reports whether cfg has TLS configured with a certificate.
func UsesTLS(cfg *Config) bool {
	return cfg.TLS.CertFile != "" && cfg != nil && cfg.TLS != nil
}

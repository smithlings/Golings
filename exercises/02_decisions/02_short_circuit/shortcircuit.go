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
//  2. Make UsesTLS return false for a nil *Config or a nil TLS field
//     instead of panicking.
//
// Done when: UsesTLS returns true only for a Config whose TLS has a
// CertFile, and false without panicking for nil, no TLS, or no cert.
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

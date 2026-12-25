// I AM NOT DONE

// && and || stop as soon as the answer is known. In a && b, b is never
// evaluated when a is false. In a || b, b is skipped when a is true. So
// the order of conditions matters: put the guard first and the thing it
// protects after it.
//
//	if len(args) > 0 && args[0] == "-v" { ... } // args[0] exists here
//
// Config below is a struct, a value with named fields, and cfg.Addr is one of them. A
// pointer, such as a *Config, says where a Config is, or it is nil and there is none.
// Reading a field through a nil pointer stops the program with an error (Go calls it a
// panic), so a nil check is too late after the field has been read.
//
// The output of a panic is long. Its first lines say what happened. Below them, look for
// the first line with the name of your file, shortcircuit.go: the number behind it is the
// line that failed.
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

// Wrong: + goes to the next bit when the option was on already.

package bitoptions

type Options uint8

const (
	Compress Options = 1 << iota
	Encrypt
	Verify
	Notify
)

// With returns options with the given ones turned on.
func With(options, on Options) Options {
	return options + on
}

// Without returns options with the given ones turned off.
func Without(options, off Options) Options {
	return options &^ off
}

// Has reports whether all the wanted options are on.
func Has(options, wanted Options) bool {
	return options&wanted == wanted
}

// Wrong: Verify is repaired, and now it has the number of Notify.

package bitoptions

type Options uint8

const (
	Compress Options = 1
	Encrypt  Options = 2
	Verify   Options = 4
	Notify   Options = 4
)

// With returns options with the given ones turned on.
func With(options, on Options) Options {
	return options | on
}

// Without returns options with the given ones turned off.
func Without(options, off Options) Options {
	return options &^ off
}

// Has reports whether all the wanted options are on.
func Has(options, wanted Options) bool {
	return options&wanted == wanted
}

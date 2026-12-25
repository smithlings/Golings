// I AM NOT DONE

// Three programs of a removal firm read address files, and each has its own code for
// it. You write the package that they will share. Other people import it, so what you
// export today has to stay.
//
// This exercise comes in three stages. Each stage adds tests, and the runner shows
// the next one only once the current one passes. After each stage it prints how many
// lines you changed, next to what the reference changed. Write stage 1 the way you
// would at work, without guessing what comes next.
//
// An address file has one address on each line:
//
//	# Customers in May
//	Ada Berg | Hill Street 5 | Oslo
//
//	Jonas Lie | Harbour Road 12 | Bergen
//
// Done when:
//
//   - ReadFile returns an Address for each line of the file at path that has one, in
//     order. Spaces around the three parts are dropped.
//   - empty lines and lines that start with # are skipped.
//   - a line that does not have exactly three parts, or has an empty one, is an error.
//     It contains the path and the number of the line, and ReadFile then returns no
//     addresses.
//   - if the file does not exist, the error wraps fs.ErrNotExist.
//   - the file is closed afterwards, whatever happened. No line is longer than 10,000
//     bytes.
//   - Stages 2 and 3 follow. The runner shows them when you get there.
package addresses

// Address says where somebody lives.
type Address struct {
	Name   string
	Street string
	Town   string
}

// ReadFile returns the addresses in the file at path.
func ReadFile(path string) ([]Address, error) {
	return nil, nil
}

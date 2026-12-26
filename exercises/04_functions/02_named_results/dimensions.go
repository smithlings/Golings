// I AM NOT DONE

// Results can have names. Named results start at their zero values and a
// bare `return` returns them. Their best use is documentation: a
// signature like (width, height int, err error) says which int is which.
//
// Be careful with := inside a nested block. `width, err := ...` there
// declares new variables that shadow the named results, and the compiler
// refuses a bare return while the results are shadowed.
//
// In long functions, prefer explicit `return width, height, nil`: a bare
// return far from the signature hides what is returned.
//
// TODO:
//  1. Run the exercise and read the errors. "not in scope at return" means
//     that the result is shadowed.
//  2. Fix ParseDimensions so the parsed values reach the caller. Keep the
//     named results.
//
// Done when: ParseDimensions("1920x1080") returns 1920, 1080, nil,
// "800x" returns 800, 0, nil, and "1920", "widexhigh" and "1920xtall"
// return an error.
package dimensions

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseDimensions parses "1920x1080" into a width and a height.
func ParseDimensions(s string) (width, height int, err error) {
	w, h, ok := strings.Cut(s, "x")
	if !ok {
		return 0, 0, fmt.Errorf("dimensions %q: want WIDTHxHEIGHT", s)
	}
	if w != "" {
		width, err := strconv.Atoi(w)
		if err != nil {
			return
		}
	}
	if h != "" {
		height, err := strconv.Atoi(h)
		if err != nil {
			return
		}
	}
	return
}

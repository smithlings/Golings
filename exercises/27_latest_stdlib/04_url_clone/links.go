// I AM NOT DONE

// A *url.URL is a pointer: `u := base` copies the pointer, and setting
// u.RawQuery changes base for every later caller. url.Values is a map, so
// assigning it shares it the same way.
//
// Go 1.27 gave both url.URL and url.Values a Clone method that returns an
// independent deep copy, the way slices.Clone and maps.Clone do for their
// types.
//
// Before Go 1.27 the usual copy of a URL was `c := *u`, a shallow copy that
// shares the *url.Userinfo pointer.
//
// Done when: each PageLink result is right however many times PageLink is
// called, and base and defaultQuery are unchanged afterwards.
package links

import (
	"net/url"
	"strconv"
)

var defaultQuery = url.Values{"per_page": {"50"}}

// PageLink returns the URL for one page of results below base.
func PageLink(base *url.URL, page int) *url.URL {
	u := base
	q := defaultQuery
	q.Set("page", strconv.Itoa(page))
	u.RawQuery = q.Encode()
	return u
}

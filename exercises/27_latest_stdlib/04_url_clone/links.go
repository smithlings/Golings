// I AM NOT DONE

// A *url.URL is a pointer: `u := base` copies the pointer, and setting
// u.RawQuery changes base for every later caller. url.Values is a map, so
// assigning it shares it the same way.
//
// Go 1.27 added deep copies for both:
//
//	u := base.Clone()          // *url.URL
//	q := defaults.Clone()      // url.Values
//
// Before Go 1.27 the usual copy was `c := *base`, a shallow copy that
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

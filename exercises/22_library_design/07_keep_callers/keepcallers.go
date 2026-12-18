// I AM NOT DONE

// A library has callers you never see. Changing an exported signature
// breaks them, even when it looks harmless: adding a parameter breaks
// every call, and adding a variadic one still breaks code that stores the
// function in a variable of the old type. Callers upgrade when they
// choose to, not when the library does.
//
// testdata/slug is the library. testdata/blog is an existing caller, and
// testdata/feed is a new one that wants slugs with a length limit. The
// last release of slug changed something, and blog no longer builds.
//
// Ask yourself: Which change to slug breaks blog, and how can feed get what
// it wants without it?
//
// Done when: testdata/blog builds and prints what it printed before, and
// testdata/feed builds and prints its length-limited slugs.
package keepcallers

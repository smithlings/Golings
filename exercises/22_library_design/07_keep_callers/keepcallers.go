// I AM NOT DONE

// A library has callers you never see. Changing an exported signature
// breaks them, even when it looks harmless: adding a parameter breaks
// every call, and adding a variadic one still breaks code that stores the
// function in a variable of the old type. New behaviour goes under a new
// name, the way http.NewRequestWithContext sits next to http.NewRequest.
//
// testdata/slug is the library. testdata/blog is an existing caller, and
// testdata/feed is a new one that wants slugs with a length limit. The
// last release of slug changed something, and blog no longer builds.
//
// TODO:
//  1. testdata/blog builds and prints what it printed before.
//  2. testdata/feed builds and gets its length-limited slugs.
//
// Ask yourself: Which change to slug breaks blog, and why would a new function
// name avoid it?
package keepcallers

// I AM NOT DONE

// A package called utils (or common, helpers, misc, shared) says nothing
// about its contents, so unrelated code collects in it: slug code next to
// retry code next to money code, each with its own imports. Callers read
// utils.Slugify and learn nothing from the package name.
//
// Split a grab bag by what each piece provides, so the package name says
// half of what each call does, and the function name need not say it again:
//
//	utils.ChecksumFile(p)  ->  crc.File(p)
//
// This project is an application, so the new packages go under internal/.
//
// Ask yourself: Who else has to care when somebody changes how Words cuts a
// text?
//
// Done when: in testdata/project
//
//   - there is no utils/. The function that makes a slug and the one that
//     estimates the reading time are in two packages under internal/. You
//     choose the names. No exported function says the name of its package
//     again, as crc.CrcFile would.
//   - Words is there once, and both use it. It fits into either package, or
//     into one of its own. Be able to say why you put it where it is.
//   - the functions still take and return the same types, go vet ./... is
//     clean, and go run . prints the same line as before.
package grabbag

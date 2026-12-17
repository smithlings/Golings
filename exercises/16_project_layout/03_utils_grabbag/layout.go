// I AM NOT DONE

// A package called utils (or common, helpers, misc, shared) says nothing
// about its contents, so unrelated code collects in it: slug code next to
// retry code next to money code, each with its own imports. Callers read
// utils.Slugify and learn nothing from the package name.
//
// Split a grab bag by what each piece provides, so the package name says
// half of what each call does:
//
//	utils.FormatMoney(c)  ->  money.Format(c)
//	utils.RetryHTTP(f)    ->  retry.Do(f)
//
// This project is an application, so the new packages go under internal/.
//
// Ask yourself: What does the package name tell a reader that utils does not?
//
// Done when: testdata/project has no utils/, Slugify lives on as slug.Make in
// internal/slug and ReadingTime as readtime.Estimate in internal/readtime, go
// vet ./... is clean, and go run . prints the same line as before.
package grabbag

# Credits

These are the sources this repo was built from: where the ideas came from,
what the exercises were checked against, and the libraries it depends on.
No text or example code was copied from any of them. Every exercise was
written for this repo.

## The source book

Wei-Meng Lee, *Go Programming Language For Dummies*, Wiley, 2021.
ISBN 978-1-119-78619-1.

The book's table of contents set the first chapter list and the order of
topics. The book was written against Go 1.15. Where the language or standard
library has since added a better way (the `slices` and `maps` packages,
`min` and `max`, ServeMux patterns, `for range n`), the exercises teach the
newer way.

| Book chapter | Covered in |
| --- | --- |
| 1 Hello, Go! | 01_basics, and cross-compiling in 15_packages_modules/05_build_constraints |
| 2 Working with Different Data Types | 01_basics |
| 3 Making Decisions | 02_decisions |
| 4 Using Loops | 03_loops |
| 5 Grouping Code into Functions | 04_functions |
| 6 Arrays and Slices | 05_slices |
| 7 Structs | 06_structs |
| 8 Maps | 07_maps |
| 9 JSON | 08_json, 27_latest_stdlib/03_json_v2 |
| 10 Interfaces | 09_interfaces |
| 11 Goroutines | 12_goroutines |
| 12 Channels | 13_channels |
| 13 Packages | 15_packages_modules, 16_project_layout |
| 14 Modules | 15_packages_modules, and testing in 14_testing |
| 15 Consuming Web APIs | 17_http_client |
| 16 REST APIs | 18_http_server |
| 17 Databases | 19_databases |
| 18 Ten Useful Go Packages | replaced by 21_ecosystem |
| 19 Ten Great Go Resources | the further reading list below |

Three parts of the book have no exercises. Installing Go and choosing an
IDE are covered on go.dev, and the steps change between releases. Setting up
a MySQL server is skipped because 19_databases uses SQLite, which needs no
server, and the `database/sql` code is the same for both. Most of the
packages in chapter 18 are unmaintained or replaced by the standard library,
so 21_ecosystem uses libraries in wide use today.

## Format

- [rustlings](https://github.com/rust-lang/rustlings): small broken
  programs, a watch mode, and the `I AM NOT DONE` marker.

## Go documentation used to write and check the exercises

- [The Go Programming Language Specification](https://go.dev/ref/spec)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Doc Comments](https://go.dev/doc/comment), for 15_packages_modules/06_doc_comments
- [Organizing a Go module](https://go.dev/doc/modules/layout), the official
  layout guide behind 16_project_layout
- The release notes for every version from [Go 1.18](https://go.dev/doc/go1.18)
  to [Go 1.27](https://go.dev/doc/go1.27), and `api/go1.27.txt` from the Go
  distribution for 27_latest_stdlib
- The package documentation on [pkg.go.dev](https://pkg.go.dev) for every
  standard package the exercises use
- Go blog posts:
  - [Error handling and Go](https://go.dev/blog/error-handling-and-go), Andrew Gerrand, 2011
  - [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors), Damien Neil and Jonathan Amsterdam, 2019
  - [Fixing For Loops in Go 1.22](https://go.dev/blog/loopvar-preview), David Chase and Russ Cox, 2023
  - [Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements), Jonathan Amsterdam, 2024
  - [Structured Logging with slog](https://go.dev/blog/slog), Jonathan Amsterdam, 2023
  - [Range Over Function Types](https://go.dev/blog/range-functions), Ian Lance Taylor, 2024
  - [Testing concurrent code with testing/synctest](https://go.dev/blog/synctest), Damien Neil, 2025
  - [Traversal-resistant file APIs](https://go.dev/blog/osroot), Damien Neil, 2025

## Other sources

- [golang-standards/project-layout](https://github.com/golang-standards/project-layout):
  the directory names used in 16_project_layout. It is a community
  collection, and its README says it is not an official Go standard.
- Dave Cheney, [Don't just check errors, handle them gracefully](https://dave.cheney.net/2016/04/27/dont-just-check-errors-handle-them-gracefully),
  2016. The rules on handling an error once and adding context as it goes
  up in 10_errors come from here.
- The [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md),
  sections "Handle Errors Once" and "Error Wrapping". The advice to leave
  "failed to" out of error messages in 10_errors comes from here.
- [RFC 9562](https://www.rfc-editor.org/rfc/rfc9562) (UUIDs, version 7
  ordering) and [RFC 8259](https://www.rfc-editor.org/rfc/rfc8259) (JSON).

- [smithlings/Golings issue 3](https://github.com/smithlings/Golings/issues/3):
  the router in 24_idioms/01_router_status, written to look finished and
  hide a bug.
- Andreas Zeller and Ralf Hildebrandt, "Simplifying and Isolating
  Failure-Inducing Input", *IEEE Transactions on Software Engineering*
  28(2), 2002. Delta debugging, which 25_instinct/01_minimise_repro has
  the learner do by hand.
- Andreas Zeller, *Why Programs Fail*, second edition, Morgan Kaufmann,
  2009, for the scientific method of debugging behind the predictions in
  24_idioms and 25_instinct.
- Simon Tatham, [How to Report Bugs Effectively](https://www.chiark.greenend.org.uk/~sgtatham/bugs.html),
  on why a short reproduction is the most useful part of a bug report.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), for
  24_idioms; its "Interfaces" section and Rob Pike's
  [Go Proverbs](https://go-proverbs.github.io/) ("The bigger the interface,
  the weaker the abstraction") for 24_idioms/09_consumer_interface.

- 22_library_design: [Keeping your modules compatible](https://go.dev/blog/module-compatibility);
  Rob Pike, [Self-referential functions and the design of options](https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html), 2014;
  [Testable examples in Go](https://go.dev/blog/examples);
  the token bucket in [golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate)
  and the MDN page on [X-Forwarded-For](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-Forwarded-For)
  for 08_mixed_ratelimit.
- 23_web_app: the [html/template](https://pkg.go.dev/html/template) and
  [net/http CrossOriginProtection](https://pkg.go.dev/net/http#CrossOriginProtection)
  documentation; Filippo Valsorda, [CSRF](https://words.filippo.io/csrf/);
  the [OWASP XSS Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html);
  Alex Edwards, *Let's Go*, for layouts, form re-rendering, PRG and sessions.
- 24_idioms: [Package names](https://go.dev/blog/package-names), and the
  standard library source in `$(go env GOROOT)/src` for 08_search_std_must.
- 25_instinct: [Go Fuzzing](https://go.dev/doc/security/fuzz/) and the
  [Data Race Detector](https://go.dev/doc/articles/race_detector);
  [The Go Memory Model](https://go.dev/ref/mem) for 10_mixed_race_stats;
  the Google SRE book, [Addressing Cascading Failures](https://sre.google/sre-book/addressing-cascading-failures/),
  on retries multiplying across layers, for 06_stacked_retries.
- 26_tooling: [cmd/vet](https://pkg.go.dev/cmd/vet),
  [The cover story](https://go.dev/blog/cover),
  [Profiling Go programs](https://go.dev/blog/pprof),
  [gofmt](https://pkg.go.dev/cmd/gofmt), [go/ast](https://pkg.go.dev/go/ast),
  the [go/types tutorial](https://github.com/golang/example/tree/master/gotypes),
  and [git bisect](https://git-scm.com/docs/git-bisect).

## How the exercises are built

Three choices in how the exercises work come from these papers: each header
gives a worked example before the problem, each chapter ends with a mixed
exercise, and the runner does not move on until the current exercise
passes.

- John Dunlosky, Katherine Rawson, Elizabeth Marsh, Mitchell Nathan and
  Daniel Willingham, "Improving Students' Learning With Effective Learning
  Techniques", *Psychological Science in the Public Interest* 14(1), 2013.
  Practice testing and interleaving.
- John Sweller and Graham Cooper, "The use of worked examples as a
  substitute for problem solving in learning algebra", *Cognition and
  Instruction* 2(1), 1985.
- Slava Kalyuga, Paul Ayres, Paul Chandler and John Sweller, "The Expertise
  Reversal Effect", *Educational Psychologist* 38(1), 2003. Why the first
  exercise in a chapter is nearly solved and the last is not.
- Benjamin Bloom, "The 2 Sigma Problem", *Educational Researcher* 13(6),
  1984. Mastery before moving on.

## Libraries

The exercises import these modules. Each is under its own licence, listed here.

| Module | Used in | Licence |
| --- | --- | --- |
| [github.com/stretchr/testify](https://github.com/stretchr/testify) | 21_ecosystem | MIT |
| [github.com/google/go-cmp](https://github.com/google/go-cmp) | 21_ecosystem | BSD-3-Clause |
| [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync) | 21_ecosystem (errgroup) | BSD-3-Clause |
| [golang.org/x/time](https://pkg.go.dev/golang.org/x/time) | 21_ecosystem (rate) | BSD-3-Clause |
| [github.com/spf13/cobra](https://github.com/spf13/cobra) | 21_ecosystem | Apache-2.0 |
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | 19_databases | BSD-3-Clause |

The tools listed in `exercises/21_ecosystem/README.md` are mentioned, not
used.

Go modules that only come in through these (such as `github.com/google/uuid`
and `github.com/spf13/pflag`) are listed in `go.mod` as indirect
dependencies and are not imported by any exercise.

Tools for working on the repo itself, not needed to do the exercises:
[lefthook](https://github.com/evilmartians/lefthook) (git hooks, optional)
and [git-cliff](https://git-cliff.org) (changelog, used by `release.sh`).

## Further reading

From the book's list of resources, the ones that are still maintained:

- [A Tour of Go](https://go.dev/tour)
- [Go by Example](https://gobyexample.com)
- [The Go FAQ](https://go.dev/doc/faq)
- [The Go Playground](https://go.dev/play)
- [Gophercises](https://gophercises.com)

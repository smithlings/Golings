# Library design: code other people import

A program has one caller, you. A library has callers you never see, and
every exported name is a promise to them. The rules the exercises drill:

1. Make the zero value useful. `var m Meter` should work, and so should a
   Meter inside someone else's struct.
2. Accept interfaces, return concrete types. Take `io.Reader`, not
   `*os.File`. Return the struct, not an interface with one
   implementation; the caller declares the interface it needs.
3. Export as little as possible. Helpers stay lower case. `go doc -all .`
   lists what you have promised.
4. Pick the settings style for the callers:

   | Style | When | Example |
   | --- | --- | --- |
   | Positional parameters | One or two settings every caller must give | `strings.Repeat(s, n)` |
   | Config struct, zero field means default | Many settings, set together or loaded from a file | `http.Server{Addr: ":8080"}` |
   | Functional options | Most callers want the defaults; settings get added over time | `New(10, WithBurst(3))` |

5. Write `Example` functions with `// Output:`. They show up in go doc
   and go test runs them, so they cannot go stale. An Example without the
   output comment is compiled and never run.
6. Exported errors are API. Return the sentinel or wrap it with `%w`.
   `%v` and a second `errors.New` with the same text both break
   `errors.Is`.
7. Do not break callers. Adding a parameter, even a variadic one, changes
   the function's type. Add a new function next to the old one, the way
   `http.NewRequestWithContext` sits next to `http.NewRequest`.
8. Start the package with `// Package name ...`, one sentence on what it
   is for. It is the first line of go doc and of pkg.go.dev.

Further reading: [Effective Go](https://go.dev/doc/effective_go),
[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments),
[Keeping your modules compatible](https://go.dev/blog/module-compatibility),
[Self-referential functions and the design of options](https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html),
[Testable examples in Go](https://go.dev/blog/examples), and
[Go doc comments](https://go.dev/doc/comment).

# golings

Small broken Go programs that you fix one at a time. Each one is about one idea and is
checked by `go test`.

You need git, Go 1.27 or later and, on Linux and Windows, a C compiler.
[Getting started](guides/getting-started.md) has every step for a new computer.

```
git clone https://github.com/smithlings/golings && cd golings
go run ./cmd/golings watch
```

`watch` opens the first unfinished exercise and re-checks it every time you save. When the
test passes, delete the `// I AM NOT DONE` line to move on. If you are stuck, try
`go run ./cmd/golings hint`. The answers are in `solutions/`.

## Known issues

- Only run on Linux so far. macOS and Windows are untested.
- Your editor, `go build ./...` and `go vet ./...` report errors under `exercises/`. Those
  are the exercises.
- Nothing in `exercises/` or `solutions/` is meant for production.

## Guides

- [Getting started](guides/getting-started.md)
- [Chapters](guides/chapters.md)
- [Using golings](guides/usage.md): the commands and the kinds of exercise
- [About golings](guides/about.md): what it can't teach you, and what to do after it
- [Troubleshooting](guides/troubleshooting.md)
- [Extra packs](guides/extras.md): Postgres, tracing and deployment
- [How Go runs your code](guides/how-go-runs-your-code.md), for after chapter 13
- [Instincts](guides/instincts.md). It has spoilers, so do a few triage exercises first.
- [Writing an exercise](guides/writing-exercises.md), [recall exercises](guides/recall.md)
  and [the latest_stdlib chapter](guides/latest-stdlib.md), for contributors
- [Credits and further reading](CREDITS.md)

## Licence

MIT. See [LICENSE](LICENSE).

## Lore

The name and the format come from [rustlings](https://github.com/rust-lang/rustlings).

This started as something for my friends and I to play and learn go. Some of us have been using it prior to major std lib changes like `slices` came out.

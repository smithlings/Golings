# The latest_stdlib chapter and its rotation

The last chapter, `exercises/NN_latest_stdlib`, holds one exercise per
notable change in the newest Go release, and nothing older. The repo's
`go.mod` names that release on its `go` line, and the chapter README names it
in its title. Today both say 1.27.

When a new Go release ships, the chapter's exercises move into the topical
chapters they belong to, and the chapter is rebuilt for the new release. The
directory keeps its name.

## The rule

1. Every exercise in latest_stdlib has a row in the chapter README's table
   saying which chapter it moves to. An exercise without a destination does
   not get merged.
2. The chapter's mixed exercise is deleted at rotation. The exercises that
   moved already cover its ideas.
3. Nothing in the rest of the repo may depend on latest_stdlib. Other
   chapters may use APIs from the current release (the errors chapter uses
   `errors.AsType`, for example), but they teach them in their own header.
4. After rotation, no chapter may still teach what the new release replaced.
   If a release adds a standard-library answer to something a chapter does
   with a third-party package or a hand-rolled helper, that chapter changes
   in the same rotation. Go 1.27 did this to the ecosystem chapter: its
   `github.com/google/uuid` exercise was removed when `uuid` joined the
   standard library.

## Steps for a new release

Using Go 1.28 as the example.

1. Install Go 1.28 and change the `go` line in `go.mod` to `go 1.28`. Update
   the Go version in `.github/workflows/ci.yml` and in the README's
   requirements.
2. Change the `toolchain` line in `go.mod` and `Release` in
   `internal/gotool/gotool.go` to the new release (the test in that package
   fails until both agree). Then redo the answers that depend on the
   release, because their tests refuse to run on any other one:
   - `24_idioms/08_search_std_must`: recount the packages under
     `$(go env GOROOT)/src` with a `func Must...`, and update the hash and
     the count in the solution's ANSWER.
   - `26_tooling/03_slow_report`: rerun the profile and confirm the hot
     function is still the one in ANSWER. A compiler change to inlining can
     move it.
   Also bump `Release` for a point release when either answer changes.
3. Run `go run ./cmd/golings verify solutions`. A release can change
   behaviour as well as add API. Go 1.27 changed some `encoding/json` error
   text and made `go test` run the `stdversion` check. Fix anything that
   fails before moving files.
4. Move each 1.27 exercise to the chapter its table row names, in both
   `exercises/` and `solutions/`. Put it before that chapter's mixed
   exercise and renumber the chapter so there are no gaps.
5. Edit the moved headers. "Go 1.27 added X" becomes a plain explanation of
   X with "(since Go 1.27)" after the first mention. Drop sentences that only
   made sense next to the other 1.27 exercises.
6. Delete the 1.27 mixed exercise from both trees.
7. Apply rule 4: grep the other chapters, `guides/writing-exercises.md`'s
   table of old and new idioms, and `exercises/21_ecosystem/README.md` for
   anything 1.28 makes outdated.
8. Read the [Go 1.28 release notes](https://go.dev/doc/go1.28) and
   `$(go env GOROOT)/api/go1.28.txt`. Pick the changes a working Go
   programmer will meet. Write one exercise each, then a mixed exercise that
   also uses at least one earlier chapter.
9. Rewrite the chapter README: the release and its month, the table with a
   destination for every exercise, and the list of changes left out with the
   reason for each.
10. Run both checks from the README's "Checking the repo" section: every
   exercise fails as shipped, every solution passes.
11. Add any new source you used to `CREDITS.md`.

# Latest standard library: Go 1.27

This chapter covers what changed in the newest Go release, Go 1.27
(August 2026). The other chapters are organised by topic. This one is
organised by release, so new APIs are easy to find while they are new. It
is rebuilt for each release, following the rule in
[guides/latest-stdlib.md](../../guides/latest-stdlib.md).

Sources: the [Go 1.27 release notes](https://go.dev/doc/go1.27) and
`api/go1.27.txt` in the Go distribution (`$(go env GOROOT)/api/go1.27.txt`),
which lists every exported symbol the release added.

03_json_v2 has a `PREDICT.md`: answer its questions before you run it.

| Exercise | Go 1.27 change | Moves to when Go 1.28 ships |
| --- | --- | --- |
| 01_strings_cutlast | `strings.CutLast`, `bytes.CutLast` | 20_stdlib_modern |
| 02_uuid_v7 | new `uuid` package | 20_stdlib_modern |
| 03_json_v2 | `encoding/json/v2` is a standard package | 08_json |
| 04_url_clone | `URL.Clone`, `Values.Clone` | 17_http_client |
| 05_test_server | `httptest.NewTestServer` | 17_http_client |
| 06_generic_methods | methods with their own type parameters (language) | 11_generics |
| 07_mixed_release_manifest | several of the above | deleted. The 1.28 chapter gets its own mixed exercise |
| 08_review_new_json | the switch from `encoding/json` to `encoding/json/v2` | 08_json |

Changes in 1.27 with no exercise, and why:

- `(*rand.Rand).N` in `math/rand/v2`: `rand.N`, now also as
  a method of a generator with a seed. `r.N(6) + 1` is a die.
- `crypto/mldsa` and ML-DSA in `crypto/tls` and `crypto/x509`. Most
  programs only meet post-quantum signatures as TLS configuration.
- `hash/maphash.Hasher`, `go/types.Hasher`: for people writing their own
  hash tables or analysis tools.
- `math/big.Int.Divide` with rounding modes, `database/sql/driver.RowsColumnScanner`,
  `go/constant`, `go/scanner`, `go/token` additions: library and driver authors.
- `testing/synctest.Sleep`, which is `time.Sleep` followed by
  `synctest.Wait`. 14_testing/07_synctest covers synctest itself.
- `net/http.Server.MaxHeaderValueCount`, `DisableClientPriority`: server
  tuning.
- Tool changes: `go test` now runs the `stdversion` vet check, `go doc`
  accepts `pkg@version`, `go fix` has new modernizers, and the `printf`
  check reports `%w` with a pointer to an error type. These are in the
  release notes.

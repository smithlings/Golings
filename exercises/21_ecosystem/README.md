# Tools you will meet next

The exercises in this chapter use libraries you import. This list is for
tools and libraries with no exercise.

| Tool | What it is for |
| --- | --- |
| [gopls](https://go.dev/gopls) | The Go team's language server, used by most editors for completion, renaming and errors. |
| [staticcheck](https://staticcheck.dev) | A linter that finds bugs `go vet` does not, such as unused code and deprecated calls. |
| [golangci-lint](https://golangci-lint.run) | Runs staticcheck and many other linters in one pass, configured in `.golangci.yml`. |
| [govulncheck](https://go.dev/doc/security/vuln) | Reports known vulnerabilities in your dependencies, limited to functions your code calls. |
| [air](https://github.com/air-verse/air) | Rebuilds and restarts a server when you save a file. |
| [sqlc](https://sqlc.dev) | Generates typed Go functions from SQL queries you write. |
| [pgx](https://github.com/jackc/pgx) | The usual Postgres driver. Use it through `database/sql` with `pgx/v5/stdlib`, or through its own API. |
| [chi](https://github.com/go-chi/chi) | A router built on `net/http`. Since Go 1.22, `http.ServeMux` handles methods and path parameters, so chi is mainly useful for route groups and its middleware. |
| [testcontainers-go](https://golang.testcontainers.org) | Starts databases and other services in Docker from a test. |
| [GoReleaser](https://goreleaser.com) | Builds and publishes release binaries for each OS and architecture from one config file. |
| [google/uuid](https://github.com/google/uuid) | The common UUID library before Go 1.27 added `uuid` to the standard library. New code can use the standard package. |

Since Go 1.24 you can pin a tool in `go.mod` with the `tool` directive and
run it with `go tool`:

```
go get -tool honnef.co/go/tools/cmd/staticcheck@latest
go tool staticcheck ./...
```

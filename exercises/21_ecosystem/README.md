# The ecosystem

The exercises in this chapter use libraries you import. 01 to 05 show one library
each. 10 to 12 belong together: they are about rules that other programs can read.

## Rules that leave the program

- **JSON Schema** is a JSON format that says what other JSON has to look like:
  `{ "type": "integer", "minimum": 5 }`. Nearly every language has a library that
  checks with it.
- **OpenAPI** is a JSON format that describes a whole HTTP API: paths, methods,
  bodies and answers. Since version 3.1, the bodies and answers in it are JSON
  Schema. Tools make pages for people, clients and test requests from it.
- **Schema first**: people write the description before the code, and the code is
  generated from it or checks with it. It fits when several teams or languages have
  to agree first. The `.proto` files in 27_beyond_rest work like this.
- **Code first**: the description comes out of the code. It fits when one team owns
  the server, and the others only read what it can do.

Exercises 10 and 11 are code first. The schema comes from a struct, and the document
from the list of routes. Exercise 12 starts from the document, as schema first does.

You do not always need this. If one team owns both ends and both are in Go, they can
share a package with the structs. For a few routes that hardly change, a typed
document is enough, and a generator is one more thing to look after. When the rules
change often, a typed document is a second copy that somebody will forget.

| Library or tool | What it is for |
| --- | --- |
| [jsonschema-go](https://github.com/google/jsonschema-go) | Makes a JSON Schema from a struct, and checks JSON with a schema. Used in 10 to 12. It has not reached version 1, so its functions may still change. |
| [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) | Writes Go types, clients and servers from an OpenAPI document, the finished form of exercise 12. It reads OpenAPI 3.1 since v2.8.0. |
| [kin-openapi](https://github.com/getkin/kin-openapi) | Reads OpenAPI documents, and checks requests with them. |
| [huma](https://github.com/danielgtaylor/huma) | A framework that is code first: you write handlers with structs, and it checks the input and serves the document. |

## Tools you will meet next

This list is for tools and libraries with no exercise.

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

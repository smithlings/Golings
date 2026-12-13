# Error handling: how, and when

An error in Go is a value a function returns. Writing `if err != nil` is the
easy part. The skill is deciding, at each call, which of three things to do:

| Choice | When | Example |
| --- | --- | --- |
| Return it, with context | You cannot fix it here. Most errors go this way. | `return fmt.Errorf("load user %d: %w", id, err)` |
| Handle it | You can do something useful: use a default, retry, answer 404. | `if errors.Is(err, ErrNotFound) { return defaultTheme, nil }` |
| Log it and stop | You are at the top: `main`, an HTTP handler, a worker loop. | `slog.Error("import failed", "err", err)` |

The rules the exercises drill:

1. Never drop an error. `_ = f()` is only right when you have decided the
   error does not matter, and the line should say why.
2. Handle an error once. A function that logs an error and also returns it
   makes every layer above log it again.
3. Add what this function was doing as the error goes up: `open config:
   read /etc/app.toml: permission denied`. Leave out "failed to" and
   "error:", which every layer would repeat.
4. Wrap with `%w` when callers may need the cause. Use `%v` when the cause
   is an implementation detail you want to be free to change.
5. Compare with `errors.Is` and extract with `errors.As` or `errors.AsType`.
   `==` and type assertions miss wrapped errors.
6. Use a sentinel (`var ErrNotFound = errors.New("not found")`) for a
   condition callers branch on, an error type when they need fields, and
   plain `fmt.Errorf` for everything else.
7. `panic` is for bugs. Bad input, a missing file or a timeout is an error.
   A `Must` helper may panic on a value written in the source code.
8. Check the error from `Close` on anything you wrote to. Buffered data is
   often only written on close.

Further reading: [Error handling and Go](https://go.dev/blog/error-handling-and-go),
[Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors), and
the [`errors` package](https://pkg.go.dev/errors).

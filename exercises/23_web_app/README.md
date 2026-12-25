# A server-rendered web app

Chapter 18 built JSON APIs. This chapter builds the other kind of web
app: HTML pages and forms, rendered on the server with the standard
library alone. Most of the work is about the browser: it can repeat a POST,
send your cookies with a request that another site has started, and run any
script it finds in a page.

| Problem | Standard library answer |
| --- | --- |
| One layout, many pages | `{{block}}` in the layout, `{{define}}` per page, one template set per page |
| Script in user input (XSS) | `html/template`, and never `template.HTML` or `template.URL` around user data |
| A form with mistakes | re-render the same template with the values and errors, status 422 |
| Reload resends the form | Post/Redirect/Get: `http.Redirect(w, r, "/", http.StatusSeeOther)` |
| Handlers need a store | a struct holding the store; handlers are its methods |
| Who is signed in | a random ID in an `HttpOnly`, `Secure`, `SameSite=Lax` cookie, the user on the server |
| A stolen list of passwords | never store a password, only its slow, salted hash: [argon2id](https://pkg.go.dev/golang.org/x/crypto/argon2) or [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) from the Go team's `golang.org/x/crypto`, never one of your own. The exercises here compare plain passwords to stay short |
| Another site posts to yours (CSRF) | `http.NewCrossOriginProtection().Handler(mux)` (Go 1.25), and no state changes on GET |
| A file from a form | `http.MaxBytesReader` around the body, `http.DetectContentType` on the first bytes, a name of your own |
| Shipping CSS and templates | `//go:embed`, `template.ParseFS`, `http.FileServerFS` |

The rules the exercises drill:

1. A template set holds one template per name. `Parse` adds to the set
   and returns the same set.
2. Only constants written in the source may become `template.HTML`.
3. Read form fields with `r.PostFormValue`. `r.FormValue` also reads the
   query string.
4. Answer a successful POST with 303 See Other. Answer a failed one with
   the form again, not a redirect.
5. A cookie value is user input. It names a session; it does not say who
   the user is. A session ends on the server: after some time unused, after
   a longest time in use, and at logout. Every login gets a new ID.
6. GET, HEAD and OPTIONS must not change anything. CSRF protection lets
   them through.
7. Test the whole app in-process: `httptest.NewRecorder` for one request,
   `httptest.NewServer` when you need a client that follows redirects.

Further reading: the [`html/template` package](https://pkg.go.dev/html/template),
[`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection),
Filippo Valsorda, [CSRF](https://words.filippo.io/csrf/), the
[OWASP XSS Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html),
the [OWASP File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html),
the [OWASP Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html),
and Alex Edwards, *Let's Go*.

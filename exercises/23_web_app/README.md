# A server-rendered web app

Chapter 18 built JSON APIs. This chapter builds the other kind of web
app: HTML pages and forms, rendered on the server with the standard
library alone. Most of the work is not routing. It is getting the
browser-facing details right, because the browser will repeat a POST,
send cookies to anyone who asks, and run any script it finds in a page.

| Problem | Standard library answer |
| --- | --- |
| One layout, many pages | `{{block}}` in the layout, `{{define}}` per page, one template set per page |
| Script in user input (XSS) | `html/template`, and never `template.HTML` or `template.URL` around user data |
| A form with mistakes | re-render the same template with the values and errors, status 422 |
| Reload resends the form | Post/Redirect/Get: `http.Redirect(w, r, "/", http.StatusSeeOther)` |
| Handlers need a store | a struct holding the store; handlers are its methods |
| Who is signed in | a random ID in an `HttpOnly`, `Secure`, `SameSite=Lax` cookie, the user on the server |
| Another site posts to yours (CSRF) | `http.NewCrossOriginProtection().Handler(mux)` (Go 1.25), and no state changes on GET |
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
   the user is.
6. GET, HEAD and OPTIONS must not change anything. CSRF protection lets
   them through.
7. Test the whole app in-process: `httptest.NewRecorder` for one request,
   `httptest.NewServer` when you need a client that follows redirects.

Further reading: the [`html/template` package](https://pkg.go.dev/html/template),
[`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection),
Filippo Valsorda, [CSRF](https://words.filippo.io/csrf/), the
[OWASP XSS Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html),
and Alex Edwards, *Let's Go*.

// A form that fails validation should come back with the user's input
// still in the boxes and a message next to each bad field, not as a blank
// page that says "bad request". The same template that drew the empty
// form can draw the filled one, given the values and the errors. The
// status code tells clients what happened: 422 Unprocessable Entity means
// the request was well formed but its content was rejected.
//
// In a template, {{with .X}}...{{end}} draws what is inside only if X is not
// empty, and {{range .X}}...{{end}} draws it once for each element of X. Inside
// both, {{.}} is the value itself: X, or the element.
//
// A request can carry fields in two places: the query string of the URL
// and the body of a POST. http.Request has helpers for both, and some of
// them merge the two. A form field that should only come from the form
// must be read from the body alone, or a crafted link can fill it in.
//
// Done when:
//
//   - The tests use the handler from Routes.
//   - A valid signup gets 200 and a welcome.
//   - A signup with bad fields gets 422 and the form again, with the typed
//     values and one message per bad field.
//   - A field sent only in the query string counts as missing.
package formerrors

import (
	"html/template"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
)

var page = template.Must(template.New("signup").Parse(`<form method="post" action="/signup">
<input name="name" value="{{.Values.Name}}">{{with .Errors.name}}<p class="error">{{.}}</p>{{end}}
<input name="email" value="{{.Values.Email}}">{{with .Errors.email}}<p class="error">{{.}}</p>{{end}}
<button>Sign up</button>
</form>
`))

var welcome = template.Must(template.New("welcome").Parse(`<h1>Welcome, {{.Name}}</h1>`))

type Signup struct {
	Name  string
	Email string
}

type view struct {
	Values Signup
	Errors map[string]string
}

// Validate returns one message per bad field, keyed by the field's name.
func (s Signup) Validate() map[string]string {
	errs := make(map[string]string)
	if s.Name == "" {
		errs["name"] = "name is required"
	}
	if s.Email == "" {
		errs["email"] = "email is required"
	} else if _, err := mail.ParseAddress(s.Email); err != nil {
		errs["email"] = "enter an address like ada@example.com"
	}
	return errs
}

func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /signup", func(w http.ResponseWriter, r *http.Request) {
		if err := page.Execute(w, view{}); err != nil {
			slog.ErrorContext(r.Context(), "render page", "err", err)
		}
	})
	mux.HandleFunc("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		s := Signup{
			Name:  strings.TrimSpace(r.PostFormValue("name")),
			Email: strings.TrimSpace(r.PostFormValue("email")),
		}
		if errs := s.Validate(); len(errs) > 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			if err := page.Execute(w, view{Values: s, Errors: errs}); err != nil {
				slog.ErrorContext(r.Context(), "render page", "err", err)
			}
			return
		}
		if err := welcome.Execute(w, s); err != nil {
			slog.ErrorContext(r.Context(), "render welcome", "err", err)
		}
	})
	return mux
}

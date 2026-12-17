// I AM NOT DONE

// The notes app has a small JSON endpoint that page scripts call to learn
// who is signed in and which CSRF token to send with their next form post.
// Handler finds the account for a request with the lookup function it is
// given. With no account it answers 401. Otherwise it writes the account as
// JSON with the keys "name" and "csrf_token". The scripts report that the
// token is always missing. An idea from an earlier chapter is wrong in this
// code.
//
// Done when: Handler answers 401 for a request with no account, and for a
// signed-in Account answers 200 with a JSON body holding its name and the
// token it was built with by NewAccount, under "name" and "csrf_token".
package sessionapi

import (
	"encoding/json"
	"net/http"
)

// Account is the signed-in user as the page scripts see it.
type Account struct {
	Name      string `json:"name"`
	csrfToken string `json:"csrf_token"`
}

// NewAccount builds an Account for name carrying the given CSRF token.
func NewAccount(name, token string) Account {
	return Account{Name: name, csrfToken: token}
}

// Handler serves the account that lookup finds for each request.
func Handler(lookup func(*http.Request) (Account, bool)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acct, ok := lookup(r)
		if !ok {
			http.Error(w, "not signed in", http.StatusUnauthorized)
			return
		}
		body, err := json.Marshal(acct)
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
}

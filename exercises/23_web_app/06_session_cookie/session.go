// I AM NOT DONE

// A cookie is stored by the browser and sent back with every request, and
// the user can set it to anything. So a cookie that says who the user is
// lets anyone be anyone. The usual design keeps the answer on the server:
// the cookie holds a session ID, a random value too long to guess, and the
// server keeps a table from session IDs to users. A request whose ID is
// not in the table is not signed in.
//
// Cookies have attributes that limit where they go. HttpOnly hides a
// cookie from JavaScript, Secure keeps it off plain HTTP (browsers make an
// exception for localhost), SameSite=Lax stops it riding along on most
// cross-site requests, and Path says which URLs it is sent to. Signing out
// has two halves: the server forgets the session, and the browser is told
// to drop the cookie, which it does when MaxAge is negative.
//
// TODO:
//  1. A cookie made up by the client never signs anyone in.
//  2. Each login gets its own session, in a cookie with those attributes.
//  3. After logout the old cookie no longer works, for that user only.
package sessioncookie

import (
	"fmt"
	"net/http"
	"sync"
)

type App struct {
	passwords map[string]string // user to password; a real app stores hashes

	mu       sync.Mutex
	sessions map[string]string // session ID to user
}

func NewApp(passwords map[string]string) *App {
	return &App{passwords: passwords, sessions: make(map[string]string)}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("GET /me", a.me)
	mux.HandleFunc("POST /logout", a.logout)
	return mux
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	user, password := r.PostFormValue("user"), r.PostFormValue("password")
	if want, ok := a.passwords[user]; !ok || password != want {
		http.Error(w, "wrong user or password", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: user})
	http.Redirect(w, r, "/me", http.StatusSeeOther)
}

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	fmt.Fprintf(w, "Signed in as %s", c.Value)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

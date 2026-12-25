// Wrong: a padded counter is long and unique, and the next one is easy to guess.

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
	logins   int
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
	a.mu.Lock()
	a.logins++
	id := fmt.Sprintf("%020d", a.logins)
	a.sessions[id] = user
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "session", Value: id, Path: "/",
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/me", http.StatusSeeOther)
}

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	user, ok := a.user(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	fmt.Fprintf(w, "Signed in as %s", user)
}

// user returns who the request's session belongs to.
func (a *App) user(r *http.Request) (string, bool) {
	c, err := r.Cookie("session")
	if err != nil {
		return "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	user, ok := a.sessions[c.Value]
	return user, ok
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

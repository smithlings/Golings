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
// to drop the cookie.
//
// This is stage 1 of 2. The runner shows stage 2 when you get there.
//
// Done when:
//
//   - The tests use the Routes of an App from NewApp.
//   - GET /me with a cookie the client made up gets 401.
//   - A wrong password gets 401.
//   - Each login gets its own long random session ID that does not contain the
//     user name, in a cookie that is HttpOnly, Secure, SameSite=Lax and Path=/.
//   - Logout sends that cookie back with MaxAge < 0. After that the old cookie
//     gets 401, for that user only.
package sessioncookie

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type App struct {
	passwords map[string]string // user to password; a real app stores hashes

	mu       sync.Mutex
	sessions map[string]session // session ID to session
}

const (
	maxUnused = 30 * time.Minute
	maxAge    = 12 * time.Hour
)

type session struct {
	user        string
	login, used time.Time
}

func (s session) over(now time.Time) bool {
	return now.Sub(s.used) > maxUnused || now.Sub(s.login) > maxAge
}

func NewApp(passwords map[string]string) *App {
	return &App{passwords: passwords, sessions: make(map[string]session)}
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
	id := rand.Text()
	now := time.Now()
	a.mu.Lock()
	if old, err := r.Cookie("session"); err == nil {
		delete(a.sessions, old.Value)
	}
	a.sessions[id] = session{user: user, login: now, used: now}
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

// user returns who the request's session belongs to, and counts as a use of it.
func (a *App) user(r *http.Request) (string, bool) {
	c, err := r.Cookie("session")
	if err != nil {
		return "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[c.Value]
	now := time.Now()
	if !ok || s.over(now) {
		delete(a.sessions, c.Value)
		return "", false
	}
	s.used = now
	a.sessions[c.Value] = s
	return s.user, true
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

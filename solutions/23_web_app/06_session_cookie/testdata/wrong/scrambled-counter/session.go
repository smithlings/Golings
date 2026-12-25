// Wrong: a hash of 1, 2, 3 looks random, and anybody can compute it.

package sessioncookie

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type App struct {
	passwords map[string]string // user to password; a real app stores hashes

	logins   atomic.Int64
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
	sum := sha256.Sum256(fmt.Append(nil, a.logins.Add(1)))
	id := hex.EncodeToString(sum[:])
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

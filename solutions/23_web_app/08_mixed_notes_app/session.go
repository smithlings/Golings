package notesapp

import (
	"context"
	"crypto/rand"
	"net/http"
	"sync"
)

const sessionCookie = "session"

// Sessions maps session IDs to user names. The browser only ever holds
// the ID. It is safe for concurrent use.
type Sessions struct {
	mu    sync.Mutex
	users map[string]string
}

// NewSessions returns an empty session table.
func NewSessions() *Sessions {
	return &Sessions{users: make(map[string]string)}
}

// Start signs user in: it records a new random session ID and sends it
// to the browser in a cookie.
func (s *Sessions) Start(w http.ResponseWriter, user string) {
	id := rand.Text()
	s.mu.Lock()
	s.users[id] = user
	s.mu.Unlock()
	http.SetCookie(w, newCookie(id, 0))
}

// User returns the user whose session the request carries.
func (s *Sessions) User(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[c.Value]
	return user, ok
}

// End forgets the request's session and tells the browser to delete
// the cookie.
func (s *Sessions) End(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		s.mu.Lock()
		delete(s.users, c.Value)
		s.mu.Unlock()
	}
	http.SetCookie(w, newCookie("", -1))
}

func newCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

type userKey struct{}

// requireUser sends visitors without a session to the login page, and
// passes the user name to next in the request's context.
func (a *App) requireUser(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := a.sessions.User(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), userKey{}, user)
		next(w, r.WithContext(ctx))
	})
}

// userFrom returns the user that requireUser stored in ctx.
func userFrom(ctx context.Context) string {
	user, _ := ctx.Value(userKey{}).(string)
	return user
}

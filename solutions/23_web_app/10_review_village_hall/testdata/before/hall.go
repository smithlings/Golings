// Package hall is the website of a village hall.
package hall

import (
	"bytes"
	"html/template"
	"log/slog"
	"maps"
	"net/http"
	"sync"
	"time"
)

// Booking is one day in the hall.
type Booking struct {
	Name string
}

// App holds the bookings by day, such as "2026-05-04".
type App struct {
	now  func() time.Time
	mu   sync.Mutex
	days map[string]Booking
}

// NewApp returns an App without bookings. now is time.Now, except in tests.
func NewApp(now func() time.Time) *App {
	return &App{now: now, days: map[string]Booking{}}
}

// Routes returns the whole website.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.show)
	mux.HandleFunc("POST /book", a.book)
	return http.NewCrossOriginProtection().Handler(mux)
}

var page = template.Must(template.New("page").Parse(`<h1>Village hall</h1>
{{range $day, $b := .}}<h2>{{$day}}: {{$b.Name}}</h2>
{{end}}`))

func (a *App) show(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	days := maps.Clone(a.days)
	a.mu.Unlock()
	var buf bytes.Buffer
	if err := page.Execute(&buf, days); err != nil {
		slog.Error("show the bookings", "err", err)
		http.Error(w, "cannot show the bookings", http.StatusInternalServerError)
		return
	}
	buf.WriteTo(w)
}

// ahead reports whether day is a date from today on.
func (a *App) ahead(day string) bool {
	_, err := time.Parse(time.DateOnly, day)
	return err == nil && day >= a.now().Format(time.DateOnly)
}

func (a *App) book(w http.ResponseWriter, r *http.Request) {
	day, name := r.PostFormValue("day"), r.PostFormValue("name")
	if !a.ahead(day) || name == "" {
		http.Error(w, "please give a coming day and your name", http.StatusUnprocessableEntity)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, taken := a.days[day]; taken {
		http.Error(w, "the hall is taken on "+day, http.StatusConflict)
		return
	}
	a.days[day] = Booking{Name: name}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Package hall is the website of a village hall.
package hall

import (
	"bytes"
	"html/template"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Booking is one day in the hall.
type Booking struct {
	Name     string
	Messages []string // for the caretaker, oldest first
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
	mux.HandleFunc("POST /move", a.move)
	mux.HandleFunc("POST /message", a.message)
	return http.NewCrossOriginProtection().Handler(mux)
}

var page = template.Must(template.New("page").Funcs(template.FuncMap{"lines": lines}).Parse(`<h1>Village hall</h1>
{{range $day, $b := .}}<h2>{{$day}}: {{$b.Name}}</h2>
{{range $b.Messages}}<p>{{lines .}}</p>
{{end}}{{end}}`))

// lines keeps the line breaks of a message.
func lines(text string) template.HTML {
	safe := template.HTMLEscapeString(text)
	return template.HTML(strings.ReplaceAll(safe, "\n", "<br>"))
}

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

func (a *App) booked(day string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, taken := a.days[day]
	return taken
}

func (a *App) move(w http.ResponseWriter, r *http.Request) {
	from, to := r.PostFormValue("from"), r.PostFormValue("to")
	if a.booked(to) {
		http.Error(w, "the hall is taken on "+to, http.StatusConflict)
		return
	}
	if !a.ahead(to) {
		http.Error(w, "please give a coming day", http.StatusUnprocessableEntity)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	b, ok := a.days[from]
	if !ok {
		http.Error(w, "there is no booking on "+from, http.StatusNotFound)
		return
	}
	a.days[to] = b
	delete(a.days, from)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) message(w http.ResponseWriter, r *http.Request) {
	day, text := r.PostFormValue("day"), strings.TrimSpace(r.PostFormValue("text"))
	if len(text) > 200 {
		text = text[:200]
	}
	a.mu.Lock()
	b, ok := a.days[day]
	if ok && text != "" {
		b.Messages = append(b.Messages, text)
		a.days[day] = b
	}
	a.mu.Unlock()
	if !ok {
		http.Error(w, "there is no booking on "+day, http.StatusNotFound)
		return
	}
	a.show(w, r)
}

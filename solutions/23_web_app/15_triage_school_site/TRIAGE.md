# Triage: the school website

Ten pieces of the website of a school. Parents, pupils and teachers sign in there.
Pages are drawn with html/template, sessions are kept on the server, and
`http.CrossOriginProtection` stands in front of all handlers. For each piece decide:

- **fine**: it does what the text above it promises,
- **broken**: it does not, for visitors and input that will turn up,
- **depends**: a fact that is not given here decides it. Name that fact.

Some of these are fine, and some of the fine ones look wrong. Give yourself about
a minute each and do not run the code. Write the verdict, then why, then how sure
you are, from 50% (a coin toss) to 100%. The percent sign locks your answer, and
the runner explains that case before you go on to the next.

## 1. Twenty places in the pottery club

A club takes 20 children. Sign-up opens on Monday at eight, and many parents press the
button in the same second, some of them twice. The data is in SQLite, which lets only one
connection write at a time, and the others wait for their turn. `members` has the primary key
(club, child).

```go
func (s *Site) JoinClub(w http.ResponseWriter, r *http.Request) {
	club, child := r.PathValue("club"), s.childOf(r)
	_, err := s.db.ExecContext(r.Context(), `
		INSERT INTO members (club, child)
		SELECT ?, ? WHERE (SELECT count(*) FROM members WHERE club = ?) < 20
		ON CONFLICT DO NOTHING`, club, child, club)
	var in bool
	if err == nil {
		err = s.db.QueryRowContext(r.Context(),
			`SELECT EXISTS (SELECT 1 FROM members WHERE club = ? AND child = ?)`, club, child).Scan(&in)
	}
	if err != nil {
		slog.Error("join club", "club", club, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	if !in {
		http.Error(w, "This club is full.", http.StatusConflict)
		return
	}
	http.Redirect(w, r, "/clubs/"+club, http.StatusSeeOther)
}
```

Verdict: fine
Why: counting and inserting are one statement, and only one connection writes at a time
Sure: 75%

## 2. Points for the test

A teacher enters the points of a test for the whole class. The field of a pupil who was
ill stays empty. The report for the parents shows the average, and leaves out every pupil
who has no entry in the map. The browser lets nobody type anything but digits.

```go
func (s *Site) SavePoints(w http.ResponseWriter, r *http.Request) {
	test := r.PathValue("test")
	points := make(map[string]int)
	for _, pupil := range s.pupils(test) {
		n, _ := strconv.Atoi(r.PostFormValue("points-" + pupil))
		points[pupil] = n
	}
	if err := s.store.SavePoints(r.Context(), test, points); err != nil {
		slog.Error("save points", "test", test, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/tests/"+test, http.StatusSeeOther)
}
```

Verdict: broken
Why: Atoi of an empty field is 0 with an error, so a pupil who was ill gets 0 points
Sure: 85%

## 3. Back to where you were

Who opens `/marks` without being signed in is sent to `/signin?next=/marks`. The sign-in page
puts that text into a hidden field of its form, called `next`. After signing in, a visitor
must land on a page of this website. `s.check` compares name and password, and `s.begin`
starts a new session and sets its cookie.

```go
func (s *Site) SignIn(w http.ResponseWriter, r *http.Request) {
	user, ok := s.check(r.PostFormValue("name"), r.PostFormValue("password"))
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		s.draw(w, "signin.html", "Wrong name or password.")
		return
	}
	s.begin(w, user)

	next := r.PostFormValue("next")
	if !strings.HasPrefix(next, "/") {
		next = "/"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}
```

Verdict: broken
Why: next can be //evil.example, which starts with a slash and is another website
Sure: 60%

## 4. Search the news

Everybody may read the news of the school. The search form is `<form method="get">` with one
field, `q`. LIKE with % on both sides finds the words anywhere in the title. The page shows
the words again, above the list of what was found.
`s.draw` executes an html/template.

```go
func (s *Site) Search(w http.ResponseWriter, r *http.Request) {
	words := r.URL.Query().Get("q")
	rows, err := s.db.QueryContext(r.Context(),
		`SELECT title FROM news WHERE title LIKE ? ORDER BY day DESC LIMIT 20`, "%"+words+"%")
	if err != nil {
		slog.Error("search", "words", words, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	page := Results{Words: words}
	for rows.Next() {
		var title string
		if err = rows.Scan(&title); err != nil {
			break
		}
		page.Titles = append(page.Titles, title)
	}
	if err := errors.Join(err, rows.Err()); err != nil {
		slog.Error("search", "words", words, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	s.draw(w, "search.html", page)
}
```

Verdict: fine
Why: the words go to the database as a value and to the page through html/template
Sure: 80%

## 5. The busy front page

Before eight in the morning the front page is opened hundreds of times a minute. It shows the
news and the lunch menu, inside the layout that all pages of the site share. Drawing it takes
300 ms. News may appear a minute late. `s.render` executes the templates with everything they
need for this request.

```go
func (s *Site) Front(w http.ResponseWriter, r *http.Request) {
	page, err := s.frontPage(r)
	if err != nil {
		slog.Error("front page", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	w.Write(page)
}

func (s *Site) frontPage(r *http.Request) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.drawn) > time.Minute {
		page, err := s.render("front.html", r)
		if err != nil {
			return nil, err
		}
		s.front, s.drawn = page, time.Now()
	}
	return s.front, nil
}
```

Verdict: depends
Why: whether the shared layout shows anything about the visitor, such as the name
Sure: 70%

## 6. One more entry in the menu

All pages have the same menu. On the page with the marks it gets one more entry, which is not
the same for teachers and for parents. `s.draw` executes the template and reads the menu while
it writes the page. `NewSite` runs once, when the program starts.

```go
func NewSite() *Site {
	menu := make([]Link, 0, 10)
	menu = append(menu, Link{"News", "/news"}, Link{"Lunch", "/lunch"}, Link{"Clubs", "/clubs"})
	return &Site{base: Page{School: "Hill School", Menu: menu}}
}
```

```go
func (s *Site) Marks(w http.ResponseWriter, r *http.Request) {
	page := s.base // a copy, so the title below stays on this page
	page.Title = "Marks"
	if s.user(r).Teacher {
		page.Menu = append(page.Menu, Link{"Enter marks", "/marks/new"})
	} else {
		page.Menu = append(page.Menu, Link{"My children", "/children"})
	}
	s.draw(w, "marks.html", page)
}
```

Verdict: broken
Why: the copied Page still shares the array of the menu, which has room for ten
Sure: 75%

## 7. Photos on the website

Parents say whether photos of their child may appear. The form has one checkbox,
`<input type="checkbox" name="photos" value="yes">`, and it is ticked if the stored answer is
yes. For a box that is not ticked, a browser sends nothing at all. Without a yes the school
shows no photos.

```go
func (s *Site) SavePhotos(w http.ResponseWriter, r *http.Request) {
	allowed := r.PostFormValue("photos") == "yes"
	if err := s.store.SetPhotos(r.Context(), s.childOf(r), allowed); err != nil {
		slog.Error("save photos", "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/child", http.StatusSeeOther)
}
```

Verdict: fine
Why: no field means that the box is not ticked, and that is a no
Sure: 85%

## 8. The computers in the library

Two computers in the school library are used by pupils, parents and teachers. On the first page
that a browser opens, it gets a cookie with a long random ID, and the language somebody picks is
kept under that ID. `s.visitor` returns the ID from the cookie. Signing out deletes the entry in
`s.users`.

```go
func (s *Site) SignIn(w http.ResponseWriter, r *http.Request) {
	user, ok := s.check(r.PostFormValue("name"), r.PostFormValue("password"))
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		s.draw(w, "signin.html", "Wrong name or password.")
		return
	}
	id := s.visitor(r)
	s.mu.Lock()
	s.users[id] = user
	s.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
```

Verdict: broken
Why: the ID was in the browser before the sign-in, so whoever saw it then is signed in too
Sure: 65%

## 9. The timetable

`s.store.Lessons` returns the lessons of a class, and an empty list for a class that has none.
The page then shows an empty table. Whatever goes wrong on our side has to show up in the log.

```go
func (s *Site) Timetable(w http.ResponseWriter, r *http.Request) {
	class := r.PathValue("class")
	lessons, err := s.store.Lessons(r.Context(), class)
	if err != nil {
		s.failed(w, "timetable", err)
		return
	}
	var page bytes.Buffer
	if err := s.pages.ExecuteTemplate(&page, "timetable.html", lessons); err != nil {
		s.failed(w, "timetable", err)
		return
	}
	page.WriteTo(w)
}
```

```go
func (s *Site) failed(w http.ResponseWriter, page string, err error) {
	slog.Error("page failed", "page", page, "error", err)
	http.Error(w, "Please try again.", http.StatusInternalServerError)
}
```

Verdict: fine
Why: the last WriteTo can only fail when the visitor is gone
Sure: 80%

## 10. Leave the choir with one click

Once a month the parents of each singer get a mail with their own link to this address. One
click is enough, without signing in. The code in the link cannot be guessed. Many parents get
their mail through a service that opens every link in it first, to look for viruses.

```go
func (s *Site) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /choir/leave/{child}/{code}", s.LeaveChoir)
}
```

```go
func (s *Site) LeaveChoir(w http.ResponseWriter, r *http.Request) {
	child := r.PathValue("child")
	if !s.codeFits(child, r.PathValue("code")) {
		http.Error(w, "This link is not valid.", http.StatusNotFound)
		return
	}
	if err := s.store.LeaveChoir(r.Context(), child); err != nil {
		slog.Error("leave choir", "child", child, "error", err)
		http.Error(w, "Please try again.", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, "Your child is no longer in the choir.")
}
```

Verdict: broken
Why: the virus check opens the link with a GET, and that already takes the child out
Sure: 85%

## Next time
Of every value ask who could have written it, and of every GET what it changes.

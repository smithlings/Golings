package batchperrequest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	withTeachers    = `{ lessons { subject teacher { name } } }`
	withoutTeachers = `{ lessons { subject } }`
)

// database holds 30 lessons of 4 teachers and writes down how it is asked.
type database struct {
	mu      sync.Mutex
	lessons []Lesson
	names   map[int]string
	fail    error
	calls   [][]int // the ids of each call of Teachers
	users   []any   // whose request each call belonged to
}

type userKey struct{}

func newDatabase() *database {
	db := &database{names: map[int]string{1: "Ms Okoro", 2: "Mr Lind", 3: "Ms Haddad", 4: "Mr Sato"}}
	for i := range 30 {
		db.lessons = append(db.lessons, Lesson{fmt.Sprintf("subject %d", i), i%4 + 1})
	}
	return db
}

func (db *database) school() *School {
	return &School{
		Lessons: func(context.Context) ([]Lesson, error) { return db.lessons, nil },
		Teachers: func(ctx context.Context, ids []int) (map[int]string, error) {
			db.mu.Lock()
			defer db.mu.Unlock()
			db.calls = append(db.calls, slices.Sorted(slices.Values(ids)))
			db.users = append(db.users, ctx.Value(userKey{}))
			if db.fail != nil {
				return nil, db.fail
			}
			names := map[int]string{}
			for _, id := range ids {
				if name, ok := db.names[id]; ok {
					names[id] = name
				}
			}
			return names, nil
		},
	}
}

type answer struct {
	Data struct {
		Lessons []struct {
			Subject string
			Teacher *struct{ Name string }
		}
	}
	Errors []struct{ Message string }
}

// ask sends a query in the name of a user and returns the answer.
func ask(t *testing.T, h http.Handler, user, query string) answer {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(fmt.Sprintf(`{"query": %q}`, query)))
	req = req.WithContext(context.WithValue(t.Context(), userKey{}, user))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var a answer
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatalf("%s: the answer is no JSON: %v", query, err)
	}
	return a
}

// checkTeachers compares the teacher of each lesson with the names in db. A lesson
// without a teacher has the name "null".
func checkTeachers(t *testing.T, db *database, a answer) {
	t.Helper()
	if len(a.Data.Lessons) != len(db.lessons) {
		t.Fatalf("got %d lessons, want %d. Errors: %v", len(a.Data.Lessons), len(db.lessons), a.Errors)
	}
	for i, l := range a.Data.Lessons {
		got, want := "null", "null"
		if l.Teacher != nil {
			got = l.Teacher.Name
		}
		if name, ok := db.names[db.lessons[i].TeacherID]; ok && db.fail == nil {
			want = name
		}
		if l.Subject != db.lessons[i].Subject || got != want {
			t.Errorf("lesson %d is %s with %s, want %s with %s", i, l.Subject, got, db.lessons[i].Subject, want)
		}
	}
}

func checkCalls(t *testing.T, db *database, query string, want ...[]int) {
	t.Helper()
	if len(db.calls) != len(want) {
		t.Errorf("%s with %d lessons called Teachers %d times, want %d", query, len(db.lessons), len(db.calls), len(want))
	} else if !slices.EqualFunc(db.calls, want, slices.Equal[[]int]) {
		t.Errorf("%s called Teachers with the ids %v, want %v", query, db.calls, want)
	}
}

func TestOneCall(t *testing.T) {
	db := newDatabase()
	checkTeachers(t, db, ask(t, Handler(db.school()), "ada", withTeachers))
	checkCalls(t, db, withTeachers, []int{1, 2, 3, 4})
}

func TestNoCallWithoutNeed(t *testing.T) {
	db := newDatabase()
	if a := ask(t, Handler(db.school()), "ada", withoutTeachers); len(a.Data.Lessons) != 30 {
		t.Errorf("got %d lessons, want 30. Errors: %v", len(a.Data.Lessons), a.Errors)
	}
	checkCalls(t, db, withoutTeachers)

	db.lessons = nil
	checkTeachers(t, db, ask(t, Handler(db.school()), "ada", withTeachers))
	checkCalls(t, db, withTeachers)
}

func TestNextRequestAsksAgain(t *testing.T) {
	db := newDatabase()
	h := Handler(db.school())
	checkTeachers(t, db, ask(t, h, "ada", withTeachers))
	db.names[2] = "Mr Lind-Moreau"
	checkTeachers(t, db, ask(t, h, "ben", withTeachers))
	checkCalls(t, db, "the same query twice,", []int{1, 2, 3, 4}, []int{1, 2, 3, 4})
	if want := []any{"ada", "ben"}; !slices.Equal(db.users, want) {
		t.Errorf("Teachers was called with the ctx of %v, want %v", db.users, want)
	}
}

func TestRequestsAtTheSameTime(t *testing.T) {
	db := newDatabase()
	h := Handler(db.school())
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { checkCount(t, ask(t, h, "ada", withTeachers)) })
	}
	wg.Wait()
	if len(db.calls) != 8 {
		t.Errorf("8 requests at the same time called Teachers %d times, want once each", len(db.calls))
	}
}

func checkCount(t *testing.T, a answer) {
	if len(a.Data.Lessons) != 30 {
		t.Errorf("got %d lessons, want 30. Errors: %v", len(a.Data.Lessons), a.Errors)
	}
}

func TestUnknownTeacher(t *testing.T) {
	db := newDatabase()
	delete(db.names, 3)
	a := ask(t, Handler(db.school()), "ada", withTeachers)
	checkTeachers(t, db, a)
	if len(a.Errors) > 0 {
		t.Errorf("one teacher is not known, and the answer has the errors %v, want none", a.Errors)
	}
}

func TestTeachersFail(t *testing.T) {
	db := newDatabase()
	db.fail = errors.New("staff database is down")
	a := ask(t, Handler(db.school()), "ada", withTeachers)
	checkTeachers(t, db, a)
	checkCalls(t, db, "Teachers fails: "+withTeachers, []int{1, 2, 3, 4})
	if len(a.Errors) == 0 || !strings.Contains(a.Errors[0].Message, "staff database is down") {
		t.Errorf("Teachers failed, and the answer has the errors %v, want that text in them", a.Errors)
	}
}

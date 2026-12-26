// Wrong: an answer is kept and an error is not, so every lesson tries again.

package batchperrequest

import (
	"context"
	"net/http"
	"slices"
	"sync"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
)

const schema = `
	type Query {
		lessons: [Lesson!]!
	}

	type Lesson {
		subject: String!
		teacher: Teacher
	}

	type Teacher {
		name: String!
	}
`

// School reads from a database.
type School struct {
	Lessons  func(ctx context.Context) ([]Lesson, error)
	Teachers func(ctx context.Context, ids []int) (map[int]string, error) // names by id
}

// Lesson is one row of the timetable.
type Lesson struct {
	Subject   string
	TeacherID int
}

// Handler answers GraphQL requests about s.
func Handler(s *School) http.Handler {
	return &relay.Handler{Schema: graphql.MustParseSchema(schema, &queryResolver{s})}
}

type queryResolver struct{ school *School }

// Lessons resolves the field lessons of Query.
func (q *queryResolver) Lessons(ctx context.Context) ([]*lessonResolver, error) {
	lessons, err := q.school.Lessons(ctx)
	if err != nil {
		return nil, err
	}
	var ids []int
	for _, l := range lessons {
		ids = append(ids, l.TeacherID)
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	// Made for this answer. It runs when the first lesson is asked for its teacher.
	var mu sync.Mutex
	var names map[int]string
	teachers := func() (map[int]string, error) {
		mu.Lock()
		defer mu.Unlock()
		if names != nil {
			return names, nil
		}
		var err error
		names, err = q.school.Teachers(ctx, ids)
		return names, err
	}
	resolvers := []*lessonResolver{}
	for _, l := range lessons {
		resolvers = append(resolvers, &lessonResolver{l, teachers})
	}
	return resolvers, nil
}

type lessonResolver struct {
	lesson   Lesson
	teachers func() (map[int]string, error) // shared by all lessons of the answer
}

// Subject resolves the field subject of Lesson.
func (l *lessonResolver) Subject() string { return l.lesson.Subject }

// Teacher resolves the field teacher of Lesson.
func (l *lessonResolver) Teacher() (*teacherResolver, error) {
	names, err := l.teachers()
	if err != nil {
		return nil, err
	}
	name, ok := names[l.lesson.TeacherID]
	if !ok {
		return nil, nil
	}
	return &teacherResolver{name}, nil
}

type teacherResolver struct{ name string }

// Name resolves the field name of Teacher.
func (t *teacherResolver) Name() string { return t.name }

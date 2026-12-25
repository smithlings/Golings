// Sound: a type with a sync.Once holds the batch, and a map finds the ids.

package batchperrequest

import (
	"context"
	"maps"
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
	teachers := &batch{school: q.school, lessons: lessons}
	resolvers := []*lessonResolver{}
	for _, l := range lessons {
		resolvers = append(resolvers, &lessonResolver{l, teachers})
	}
	return resolvers, nil
}

type lessonResolver struct {
	lesson   Lesson
	teachers *batch
}

// Subject resolves the field subject of Lesson.
func (l *lessonResolver) Subject() string { return l.lesson.Subject }

// Teacher resolves the field teacher of Lesson.
func (l *lessonResolver) Teacher(ctx context.Context) (*teacherResolver, error) {
	names, err := l.teachers.load(ctx)
	if err != nil {
		return nil, err
	}
	name, ok := names[l.lesson.TeacherID]
	if !ok {
		return nil, nil
	}
	return &teacherResolver{name}, nil
}

type batch struct {
	school  *School
	lessons []Lesson
	once    sync.Once
	names   map[int]string
	err     error
}

func (b *batch) load(ctx context.Context) (map[int]string, error) {
	b.once.Do(func() {
		seen := map[int]bool{}
		for _, l := range b.lessons {
			seen[l.TeacherID] = true
		}
		b.names, b.err = b.school.Teachers(ctx, slices.Collect(maps.Keys(seen)))
	})
	return b.names, b.err
}

type teacherResolver struct{ name string }

// Name resolves the field name of Teacher.
func (t *teacherResolver) Name() string { return t.name }

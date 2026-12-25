// A GraphQL query is answered field by field, and each resolver looks after its own item
// only. For this one, the server gets 30 lessons and then calls Teacher 30 times:
//
//	{ lessons { subject teacher { name } } }
//
// If each call asks the database, that is 1 + 30 questions for one page. This is the N+1
// problem of 19_databases/12, and here a JOIN for every query would be wasteful:
// many clients do not want the teachers at all.
//
// The way out is a batch: something that all lessons of one answer share. It
// knows which teachers they have, asks for all of them in one go when the first one
// is needed, and keeps the answer for the others. The library calls the
// resolvers of a list at the same time, in several goroutines.
//
// Ask yourself: How long may the batch live, and who may share it?
//
// Done when: Handler serves a School, and Teachers is called as rarely as possible.
//
//   - A query for each Lesson with its teacher calls Teachers once, with each id once.
//     A query without teachers does not call it, and neither does a school without
//     lessons.
//   - The next request asks again, so it sees a teacher's new name. Its ctx is the one
//     of its own request.
//   - A lesson whose teacher is not in the map has null there. The others keep theirs.
//   - If Teachers fails, every teacher is null, and the errors of the answer say why. The
//     lessons still come, and it is not called again for this answer.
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
	teachers := sync.OnceValues(func() (map[int]string, error) {
		return q.school.Teachers(ctx, ids)
	})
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

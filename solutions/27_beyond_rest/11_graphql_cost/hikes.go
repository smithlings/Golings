// Anybody can write queries for this server. A trail has huts, a hut has trails, and the
// client says how many of each it wants, so a short text asks for 25 million rows:
//
//	{ trails(first: 5000) { huts(first: 5000) { name } } }
//
// The library has two limits, and neither helps here. graphql.MaxDepth counts levels: this
// query has three, and a deep one can be cheap. graphql.MaxSelections counts the fields after
// the fragments are put in, here three as well, and knows nothing of rows. So the server works
// out the cost itself, before it runs the query. In this exercise a field costs 1 each time it
// is needed, and what stands inside a field is needed once for each row that the field asks for:
//
//	{ trail(id: 7) { name huts(first: 20) { name } } }   # 1 + 1 + 1 + 20 = 23
//
// graph-gophers does not show us the query it has read. gqlparser, the parser behind gqlgen,
// does. An *ast.OperationDefinition is the query, with a SelectionSet: a list in which each
// entry is one of these three pointers.
//
//	*ast.Field           name          SelectionSet is empty if nothing stands inside
//	*ast.InlineFragment  ... { name }  SelectionSet
//	*ast.FragmentSpread  ...Card       Definition.SelectionSet, the fields of Card
//
// A client writes the fields of Card once, as fragment Card on Trail { name }, and can use
// them in many places. The function rows below tells you what a field asks for.
//
// Ask yourself: How many fields can a text of 60 lines stand for, if each line is a fragment
// that uses the next one twice?
//
// Done when: Handler refuses a query that costs more than Limit.
//
//   - It answers 400 with the words "too expensive", and does not ask the
//     Store for a Trail or a Hut.
//   - Fragments cost as much as their fields, in each place where they are used. A field
//     with an alias, as in a: trail(id: 7) { name }, costs the same as without.
//   - A number in a variable counts like one in the text. rows does that, if it gets them.
//   - A query that costs Limit or less gets its answer, also with 100 levels.
//   - The answer comes within seconds, also when a small text stands for more fields than
//     anybody can count.
package graphqlcost

import (
	"context"
	"encoding/json"
	"net/http"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator/rules"
)

// Limit is the highest cost of a query that the server runs.
const Limit = 1000

const schema = `
	type Query {
		trail(id: Int!): Trail
		trails(first: Int!): [Trail!]!
	}

	type Trail {
		name: String!
		next: Trail
		huts(first: Int!): [Hut!]!
	}

	type Hut {
		name: String!
		trails(first: Int!): [Trail!]!
	}
`

// tooExpensive reports whether op costs more than Limit.
func tooExpensive(op *ast.OperationDefinition, vars map[string]any) bool {
	cost := 0
	// add counts the fields of set, which is needed so many times. It is false as soon as
	// the cost is above Limit, so that nobody can keep the server busy with counting.
	var add func(set ast.SelectionSet, times int) bool
	add = func(set ast.SelectionSet, times int) bool {
		for _, selection := range set {
			ok := true
			switch s := selection.(type) {
			case *ast.Field:
				cost += times
				ok = cost <= Limit && add(s.SelectionSet, times*rows(s, vars))
			case *ast.InlineFragment:
				ok = add(s.SelectionSet, times)
			case *ast.FragmentSpread:
				ok = add(s.Definition.SelectionSet, times)
			}
			if !ok {
				return false
			}
		}
		return true
	}
	return !add(op.SelectionSet, 1)
}

// rows is the number of rows that field asks for with its argument first. It is 1 for a field
// without that argument, never less than 1, and never more than Limit+1.
func rows(field *ast.Field, vars map[string]any) int {
	first := field.Arguments.ForName("first")
	if first == nil {
		return 1
	}
	value, err := first.Value.Value(vars)
	if err != nil {
		return Limit + 1
	}
	switch n := value.(type) {
	case int64: // from the text of the query
		return int(min(max(n, 1), Limit+1))
	case float64: // from the JSON of the variables
		return int(min(max(n, 1), Limit+1))
	}
	return 1
}

// Handler answers GraphQL requests about the trails and huts of s.
func Handler(s *Store) http.Handler {
	server := graphql.MustParseSchema(schema, &query{s})
	types := gqlparser.MustLoadSchema(&ast.Source{Input: schema})
	checks := rules.NewDefaultRules()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query         string         `json:"query"`
			OperationName string         `json:"operationName"`
			Variables     map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			refuse(w, "the request is not JSON")
			return
		}
		// This also refuses a fragment that uses itself, so counting never runs in a circle.
		doc, errs := gqlparser.LoadQueryWithRules(types, body.Query, checks)
		if errs != nil {
			refuse(w, errs.Error())
			return
		}
		op := doc.Operations.ForName(body.OperationName)
		if op == nil {
			refuse(w, "there is no operation with this name")
			return
		}
		if tooExpensive(op, body.Variables) {
			refuse(w, "the query is too expensive")
			return
		}
		answer(w, http.StatusOK, server.Exec(r.Context(), body.Query, body.OperationName, body.Variables))
	})
}

func refuse(w http.ResponseWriter, message string) {
	answer(w, http.StatusBadRequest, map[string]any{"errors": []any{map[string]string{"message": message}}})
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// A client that has gone away does not need the rest.
	_ = json.NewEncoder(w).Encode(body)
}

// Store reads from a database. A list has at most first entries.
type Store struct {
	Trail  func(ctx context.Context, id int) (Trail, error)
	Trails func(ctx context.Context, first int) ([]Trail, error)
	HutsOf func(ctx context.Context, trail, first int) ([]Hut, error)
	PastOf func(ctx context.Context, hut, first int) ([]Trail, error) // the trails past a hut
}

// Trail is a path with signs. Next is the ID of the trail that goes on where it ends.
type Trail struct {
	ID   int
	Name string
	Next int
}

// Hut is a place to sleep on a trail.
type Hut struct {
	ID   int
	Name string
}

type page struct{ First int32 }

type query struct{ store *Store }

func (q *query) Trail(ctx context.Context, args struct{ ID int32 }) (*trailResolver, error) {
	t, err := q.store.Trail(ctx, int(args.ID))
	if err != nil {
		return nil, err
	}
	return &trailResolver{q.store, t}, nil
}

func (q *query) Trails(ctx context.Context, args page) ([]*trailResolver, error) {
	trails, err := q.store.Trails(ctx, int(args.First))
	return trailResolvers(q.store, trails), err
}

type trailResolver struct {
	store *Store
	trail Trail
}

func trailResolvers(s *Store, trails []Trail) []*trailResolver {
	resolvers := []*trailResolver{}
	for _, t := range trails {
		resolvers = append(resolvers, &trailResolver{s, t})
	}
	return resolvers
}

func (t *trailResolver) Name() string { return t.trail.Name }

func (t *trailResolver) Next(ctx context.Context) (*trailResolver, error) {
	next, err := t.store.Trail(ctx, t.trail.Next)
	if err != nil {
		return nil, err
	}
	return &trailResolver{t.store, next}, nil
}

func (t *trailResolver) Huts(ctx context.Context, args page) ([]*hutResolver, error) {
	huts, err := t.store.HutsOf(ctx, t.trail.ID, int(args.First))
	resolvers := []*hutResolver{}
	for _, h := range huts {
		resolvers = append(resolvers, &hutResolver{t.store, h})
	}
	return resolvers, err
}

type hutResolver struct {
	store *Store
	hut   Hut
}

func (h *hutResolver) Name() string { return h.hut.Name }

func (h *hutResolver) Trails(ctx context.Context, args page) ([]*trailResolver, error) {
	trails, err := h.store.PastOf(ctx, h.hut.ID, int(args.First))
	return trailResolvers(h.store, trails), err
}

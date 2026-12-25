// Sound: works from the inside out and remembers the cost of each fragment, so it never needs to stop.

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
	known := map[string]int{} // by the name of the fragment
	var costOf func(set ast.SelectionSet) int
	costOf = func(set ast.SelectionSet) int {
		cost := 0
		for _, selection := range set {
			switch s := selection.(type) {
			case *ast.Field:
				cost += 1 + rows(s, vars)*costOf(s.SelectionSet)
			case *ast.InlineFragment:
				cost += costOf(s.SelectionSet)
			case *ast.FragmentSpread:
				if _, ok := known[s.Name]; !ok {
					known[s.Name] = costOf(s.Definition.SelectionSet)
				}
				cost += known[s.Name]
			}
			cost = min(cost, Limit+1) // more than too much is not needed, and could overflow
		}
		return cost
	}
	return costOf(op.SelectionSet) > Limit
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

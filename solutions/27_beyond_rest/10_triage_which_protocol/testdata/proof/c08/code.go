package c08

import (
	"net/http"
	"sync/atomic"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
)

// Catalogue counts the questions to its database.
type Catalogue struct{ questions atomic.Int64 }

type query struct{ c *Catalogue }

func (q *query) Author(args struct{ ID int32 }) *author { return &author{q.c} }

type author struct{ c *Catalogue }

func (a *author) Name() string { return "Ada" }

func (a *author) Books() []*book {
	a.c.questions.Add(1)
	books := make([]*book, 10)
	for i := range books {
		books[i] = &book{a.c}
	}
	return books
}

type book struct{ c *Catalogue }

func (b *book) Title() string { return "Notes" }

func (b *book) Authors() []*author {
	b.c.questions.Add(1)
	return []*author{{b.c}, {b.c}}
}

const schema = `
	type Query  { author(id: Int!): Author }
	type Author { name: String!  books: [Book!]! }
	type Book   { title: String! authors: [Author!]! }
`

func Handler(c *Catalogue) http.Handler {
	h := &relay.Handler{Schema: graphql.MustParseSchema(schema, &query{c})}
	return http.MaxBytesHandler(h, 1000)
}

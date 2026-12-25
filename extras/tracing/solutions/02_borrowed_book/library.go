// A library has two services. The desk takes a loan and asks the catalogue where the book stands. Then
// it answers, and sends the reader a mail afterwards, because the mail server is slow. When something
// takes long, somebody wants to see the whole way of one loan. Both services make spans, but each
// one is alone in its trace, and the one of the mail is alone as well.
//
// The README of the pack shows how a trace gets from one service to the next, in the section "From
// one service to the next" (extras/tracing/README.md). In a goroutine there is something else to think of.
// The ctx of a request ends as soon as the request has been answered. 13_channels/11_why_did_it_stop had a
// function for work that goes on after that.
//
// Ask yourself: Who knows the trace ID at each step, and how does the next one learn it?
//
// Done when: a loan leaves these four spans in one trace, each under the one that stands before it with
// less space in front:
//
//	POST /loans                  the desk
//	    ask catalogue            the desk, while it waits for the answer
//	        GET /books/{id}      the catalogue
//	    send mail                the desk, after the answer
//
// And this holds too:
//
//   - If the request to the desk comes with a traceparent header, "POST /loans" is a child of the span in
//     that header. Without a header, or with one that makes no sense, a new trace begins, and the loan works all
//     the same. The catalogue does so too with its own requests.
//   - The Desk answers before the mail is sent. Mail gets a ctx that is still alive when the request is
//     over. Wait returns when the mails of all answered loans are sent.
//   - Every span ends, also when the catalogue does not know the book.
//   - What the Desk and the service of NewCatalogue answer stays the same.
package library

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// propagator puts a span into a header and reads it from there.
var propagator = propagation.TraceContext{}

// NewCatalogue returns the service that knows where the books stand.
func NewCatalogue(tracer trace.Tracer, shelves map[string]string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		_, span := tracer.Start(ctx, "GET /books/{id}")
		defer span.End()
		shelf, ok := shelves[r.PathValue("id")]
		if !ok {
			http.Error(w, "no such book", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, shelf)
	})
	return mux
}

// Desk is the service that the readers use.
type Desk struct {
	Tracer    trace.Tracer
	Catalogue string // the address of the catalogue, such as http://catalogue:8080
	Mail      func(ctx context.Context, reader, text string)

	mails sync.WaitGroup
}

// Wait returns when the mails of all answered loans are sent.
func (d *Desk) Wait() { d.mails.Wait() }

// ServeHTTP takes a loan: POST /loans?book=7&reader=ada
func (d *Desk) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	ctx, span := d.Tracer.Start(ctx, "POST /loans")
	defer span.End()

	shelf, status, err := d.ask(ctx, r.FormValue("book"))
	if err != nil {
		http.Error(w, "the catalogue does not answer", http.StatusBadGateway)
		return
	}
	if status != http.StatusOK {
		http.Error(w, "no such book", status)
		return
	}
	reader := r.FormValue("reader")
	// The request is over before the mail is sent, and ctx with it. The trace goes on.
	after := context.WithoutCancel(ctx)
	d.mails.Go(func() {
		ctx, span := d.Tracer.Start(after, "send mail")
		defer span.End()
		d.Mail(ctx, reader, "Your book stands on shelf "+shelf+".")
	})
	fmt.Fprint(w, shelf)
}

// ask returns the answer of the catalogue and its status.
func (d *Desk) ask(ctx context.Context, book string) (shelf string, status int, err error) {
	ctx, span := d.Tracer.Start(ctx, "ask catalogue")
	defer span.End()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.Catalogue+"/books/"+url.PathEscape(book), nil)
	if err != nil {
		return "", 0, err
	}
	propagator.Inject(ctx, propagation.HeaderCarrier(req.Header))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1000))
	return string(body), res.StatusCode, err
}

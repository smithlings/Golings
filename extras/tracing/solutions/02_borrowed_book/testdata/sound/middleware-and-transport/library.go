// Sound: one function around each handler reads the header, and a RoundTripper writes it. The mail takes only the span along.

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

// traced reads the span of the caller from the header.
func traced(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header))))
	})
}

var client = &http.Client{Transport: injecting{http.DefaultTransport}}

// injecting writes the current span into the header of each request.
type injecting struct{ next http.RoundTripper }

func (t injecting) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	propagator.Inject(req.Context(), propagation.HeaderCarrier(req.Header))
	return t.next.RoundTrip(req)
}

// NewCatalogue returns the service that knows where the books stand.
func NewCatalogue(tracer trace.Tracer, shelves map[string]string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, span := tracer.Start(r.Context(), "GET /books/{id}")
		defer span.End()
		shelf, ok := shelves[r.PathValue("id")]
		if !ok {
			http.Error(w, "no such book", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, shelf)
	})
	return traced(mux)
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
	traced(http.HandlerFunc(d.loan)).ServeHTTP(w, r)
}

func (d *Desk) loan(w http.ResponseWriter, r *http.Request) {
	ctx, span := d.Tracer.Start(r.Context(), "POST /loans")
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
	after := trace.ContextWithSpan(context.Background(), span)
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
	res, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1000))
	return string(body), res.StatusCode, err
}

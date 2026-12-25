package library

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

const (
	loan, ask, book, mail = "POST /loans", "ask catalogue", "GET /books/{id}", "send mail"

	// The header of somebody who asks the desk, with a trace and a span of their own.
	callerTrace, callerSpan = "4bf92f3577b34da6a3ce929d0e0e4736", "00f067aa0ba902b7"
	header                  = "00-" + callerTrace + "-" + callerSpan + "-01"
)

// services runs both, each with a memory of its own for its spans, as in real life.
type services struct {
	t                *testing.T
	desk, catalogue  *tracetest.SpanRecorder
	deskURL, bookURL string
	d                *Desk
	answered         chan struct{} // closed when the reader has the answer
	mails            chan sentMail
}

type sentMail struct {
	reader, text string
	early        bool  // it was sent before the reader had the answer
	ctxErr       error // what ctx said after the answer
}

func start(t *testing.T) *services {
	s := &services{t: t, desk: tracetest.NewSpanRecorder(), catalogue: tracetest.NewSpanRecorder(),
		answered: make(chan struct{}), mails: make(chan sentMail, 10)}
	catalogue := httptest.NewServer(NewCatalogue(tracerInto(s.catalogue), map[string]string{"7": "C4"}))
	t.Cleanup(catalogue.Close)
	s.bookURL = catalogue.URL
	s.d = &Desk{Tracer: tracerInto(s.desk), Catalogue: catalogue.URL, Mail: func(ctx context.Context, reader, text string) {
		m := sentMail{reader: reader, text: text}
		select {
		case <-s.answered:
		case <-time.After(3 * time.Second): // a desk that waits for its mail must not wait for ever
			m.early = true
		}
		m.ctxErr = ctx.Err()
		s.mails <- m
	}}
	desk := httptest.NewServer(s.d)
	t.Cleanup(desk.Close)
	s.deskURL = desk.URL
	return s
}

func tracerInto(recorder *tracetest.SpanRecorder) trace.Tracer {
	return sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)).Tracer("test")
}

// send sends one request with a time limit, and returns the status and the text.
func (s *services) send(method, url, traceparent string) (int, string) {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(s.t.Context(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	if traceparent != "" {
		req.Header.Set("traceparent", traceparent)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatalf("%s %s: %v", method, url, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return res.StatusCode, strings.TrimSpace(string(body))
}

// wait calls Wait, but not for longer than 10 seconds.
func (s *services) wait() {
	s.t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); s.d.Wait() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		s.t.Fatal("the reader had the answer, and Wait had not returned 10 seconds later")
	}
}

// span returns the only span with this name, which has to have ended.
func (s *services) span(from *tracetest.SpanRecorder, name string) sdktrace.ReadOnlySpan {
	s.t.Helper()
	var found []sdktrace.ReadOnlySpan
	// The answer can be here a moment before the last span of the server has ended.
	for end := time.Now().Add(3 * time.Second); len(found) == 0 && time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		for _, e := range from.Ended() {
			if e.Name() == name {
				found = append(found, e)
			}
		}
	}
	if len(found) != 1 {
		var all []string
		for _, e := range from.Started() {
			all = append(all, e.Name())
		}
		s.t.Fatalf("%d spans %q have ended, want 1. These were started: %q", len(found), name, all)
	}
	return found[0]
}

func (s *services) isUnder(child, parent sdktrace.ReadOnlySpan) {
	s.t.Helper()
	if child.SpanContext().TraceID() != parent.SpanContext().TraceID() {
		s.t.Errorf("the span %q is in another trace than %q", child.Name(), parent.Name())
	} else if child.Parent().SpanID() != parent.SpanContext().SpanID() {
		s.t.Errorf("the span %q is in the same trace as %q, but not directly under it", child.Name(), parent.Name())
	}
}

func (s *services) borrow(traceparent string) (top sdktrace.ReadOnlySpan) {
	s.t.Helper()
	status, text := s.send(http.MethodPost, s.deskURL+"/loans?book=7&reader=ada", traceparent)
	close(s.answered)
	if status != http.StatusOK || text != "C4" {
		s.t.Fatalf("a loan of book 7 was answered with %d %q, want 200 \"C4\"", status, text)
	}
	s.wait()
	select {
	case m := <-s.mails:
		if m.early {
			s.t.Error("the reader got the answer only after the mail was sent")
		} else if m.ctxErr != nil {
			s.t.Errorf("the reader had the answer, and the ctx of Mail said %q, so the mail would not be sent", m.ctxErr)
		}
		if m.reader != "ada" || !strings.Contains(m.text, "C4") {
			s.t.Errorf("the mail went to %q with %q, want ada and the shelf C4", m.reader, m.text)
		}
	default:
		s.t.Fatal("Wait has returned, and no mail was sent")
	}
	return s.span(s.desk, loan)
}

func TestOneTrace(t *testing.T) {
	s := start(t)
	top := s.borrow(header)
	s.isUnder(s.span(s.desk, ask), top)
	s.isUnder(s.span(s.catalogue, book), s.span(s.desk, ask))
	s.isUnder(s.span(s.desk, mail), top)
	if top.SpanContext().TraceID().String() != callerTrace || top.Parent().SpanID().String() != callerSpan {
		t.Errorf("the request came with the header %q. The span %q has the trace %s and the parent %s, want both from the header",
			header, loan, top.SpanContext().TraceID(), top.Parent().SpanID())
	}
}

func TestNewTrace(t *testing.T) {
	for _, h := range []string{"", "good morning", "00-" + strings.Repeat("0", 32) + "-" + callerSpan + "-01"} {
		s := start(t)
		top := s.borrow(h)
		if top.Parent().IsValid() || !top.SpanContext().TraceID().IsValid() {
			t.Errorf("the request came with the header %q, and the span %q has the parent %s, want a new trace", h, loan, top.Parent().SpanID())
		}
		s.isUnder(s.span(s.catalogue, book), s.span(s.desk, ask))
		s.isUnder(s.span(s.desk, mail), top)
	}
}

// Somebody else asks the catalogue, without the desk.
func TestCatalogueAlone(t *testing.T) {
	s := start(t)
	if status, text := s.send(http.MethodGet, s.bookURL+"/books/7", header); status != http.StatusOK || text != "C4" {
		t.Fatalf("the catalogue answered with %d %q", status, text)
	}
	got := s.span(s.catalogue, book)
	if got.SpanContext().TraceID().String() != callerTrace || got.Parent().SpanID().String() != callerSpan {
		t.Errorf("the catalogue got the header %q, and its span has the trace %s and the parent %s", header, got.SpanContext().TraceID(), got.Parent().SpanID())
	}
}

func TestUnknownBook(t *testing.T) {
	s := start(t)
	status, text := s.send(http.MethodPost, s.deskURL+"/loans?book=8&reader=ada", header)
	if status != http.StatusNotFound || text != "no such book" {
		t.Errorf("a loan of an unknown book was answered with %d %q, want 404 \"no such book\"", status, text)
	}
	s.wait()
	if len(s.mails) != 0 {
		t.Error("there is no such book, and the reader got a mail")
	}
	s.isUnder(s.span(s.desk, ask), s.span(s.desk, loan))
	s.isUnder(s.span(s.catalogue, book), s.span(s.desk, ask))
}

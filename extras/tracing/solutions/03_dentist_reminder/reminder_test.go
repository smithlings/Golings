package reminder

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

var (
	ada   = Patient{Name: "Ada Okafor", Phone: "+44 20 7946 0958"}
	bence = Patient{Name: "Bence Nagy-Szabo", Phone: "+36 1 555 0199"}
)

const (
	gatewayURL = "https://sms.example.com/send?token="
	token      = "s3cr3t-9f2c"
)

// call is one Remind, with the span that it left.
type call struct {
	span   tracetest.SpanStub
	err    error
	number string // where the gateway was asked to send the message
	text   string
}

// remind calls Remind with a gateway that answers with cause, and repeats in its error what it was asked to do, as
// gateways do.
func remind(t *testing.T, r Reminder, token string, cause error) call {
	t.Helper()
	exporter := tracetest.NewInMemoryExporter()
	tracer := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)).Tracer("test")
	ctx := t.Context()
	if errors.Is(cause, context.DeadlineExceeded) {
		over, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
		defer cancel()
		ctx = over
	}
	var c call
	c.err = Remind(ctx, tracer, func(ctx context.Context, url, phone, text string) error {
		c.number, c.text = phone, text
		if url != gatewayURL+token {
			t.Errorf("the gateway was called at %q, want the url with the token", url)
		}
		if cause == nil {
			return nil
		}
		said := fmt.Sprintf("POST %s: message to %s: %v", url, phone, cause)
		if cause == errReset {
			return fmt.Errorf("gateway: %w", plain{said, cause})
		}
		return fmt.Errorf("%s: %w", said, cause)
	}, gatewayURL+token, r)
	spans := exporter.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("Remind left %d spans that have ended, want 1", len(spans))
	}
	c.span = spans[0]
	return c
}

var errReset = errors.New("connection reset")

// plain is an error with nothing inside, so its own text is the innermost one. errors.Is finds its cause.
type plain struct {
	text  string
	cause error
}

func (p plain) Error() string        { return p.text }
func (p plain) Is(target error) bool { return target == p.cause }

// visible is everything in a span that a person can read, one thing per line, without IDs and times.
func visible(s tracetest.SpanStub) string {
	var b strings.Builder
	list := func(where string, attributes []attribute.KeyValue) {
		sorted := attribute.NewSet(attributes...) // their order says nothing
		for _, a := range sorted.ToSlice() {
			fmt.Fprintf(&b, "%s %s = %s\n", where, a.Key, a.Value.Emit())
		}
	}
	fmt.Fprintf(&b, "name = %s\n", s.Name)
	list("attribute", s.Attributes)
	for _, e := range s.Events {
		fmt.Fprintf(&b, "event = %s\n", e.Name)
		list("event", e.Attributes)
	}
	for _, l := range s.Links {
		list("link", l.Attributes)
	}
	fmt.Fprintf(&b, "status = %s %s\n", s.Status.Code, s.Status.Description)
	return b.String()
}

// differs returns the lines of a that b does not have.
func differs(a, b string) string {
	other := strings.Split(b, "\n")
	var out []string
	for i, l := range strings.Split(a, "\n") {
		if i >= len(other) || other[i] != l {
			out = append(out, "\t"+l)
		}
	}
	return strings.Join(out, "\n")
}

var causes = []struct {
	name  string
	cause error
	kind  string // error.type
}{
	{"sent", nil, ""},
	{"refused", ErrRefused, "refused"},
	{"busy", ErrBusy, "busy"},
	{"out of time", context.DeadlineExceeded, "timeout"},
	{"something else", errReset, "_OTHER"},
}

func reminder(p Patient) Reminder {
	return Reminder{ID: 5512, Clinic: 31, Patient: p, At: time.Date(2026, 3, 13, 9, 30, 0, 0, time.UTC)}
}

func TestNobodyIsInTheSpan(t *testing.T) {
	for _, tt := range causes {
		t.Run(tt.name, func(t *testing.T) {
			first := visible(remind(t, reminder(ada), token, tt.cause).span)
			if second := visible(remind(t, reminder(bence), token, tt.cause).span); first != second {
				t.Errorf("two reminders differ only in the patient, and support can tell from the spans who is who:\n%s\nand\n%s", differs(first, second), differs(second, first))
			}
			if second := visible(remind(t, reminder(ada), "an0ther-t0ken", tt.cause).span); first != second {
				t.Errorf("two reminders differ only in the token of the gateway, and it can be seen in the span:\n%s", differs(first, second))
			}
		})
	}
}

func TestSupportFindsIt(t *testing.T) {
	name := ""
	for i, tt := range causes {
		r := reminder(ada)
		r.ID, r.Clinic = 5512+i, 31+i
		c := remind(t, r, token, tt.cause)
		attributes := map[attribute.Key]string{}
		for _, a := range c.span.Attributes {
			attributes[a.Key] = a.Value.Emit()
		}
		for key, want := range map[attribute.Key]string{"reminder.id": fmt.Sprint(r.ID), "clinic.id": fmt.Sprint(r.Clinic), "error.type": tt.kind} {
			if got := attributes[key]; got != want {
				t.Errorf("%s: the attribute %s is %q, want %q", tt.name, key, got, want)
			}
		}
		if failed := c.span.Status.Code == codes.Error; failed != (tt.cause != nil) {
			t.Errorf("%s: the status of the span is %s", tt.name, c.span.Status.Code)
		}
		if name == "" {
			name = c.span.Name
		}
		if c.span.Name != name || name == "" {
			t.Errorf("one reminder has a span with the name %q, and another one %q, want the same for all", name, c.span.Name)
		}
	}
}

func TestTheMessageIsTheSame(t *testing.T) {
	for _, tt := range causes {
		c := remind(t, reminder(ada), token, tt.cause)
		if c.number != ada.Phone || c.text != "Dear Ada Okafor, see you tomorrow at 09:30." {
			t.Errorf("%s: the gateway was asked to send %q to %s", tt.name, c.text, c.number)
		}
		if !errors.Is(c.err, tt.cause) || tt.cause == nil && c.err != nil {
			t.Errorf("%s: Remind returned %v, want an error that wraps %v", tt.name, c.err, tt.cause)
		}
		if tt.cause != nil && !strings.Contains(c.err.Error(), ada.Name) {
			t.Errorf("%s: Remind returned %q. The caller may know the name, and had it before", tt.name, c.err)
		}
	}
}

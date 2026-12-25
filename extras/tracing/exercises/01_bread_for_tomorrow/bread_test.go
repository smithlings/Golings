package bread

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

const plan, read, reserve = "plan bread", "read orders", "reserve oven"

// bakery is a Store that notes which span was the current one.
type bakery struct {
	orders  []int
	errRead error
	panics  bool
	ovens   []error // what each oven answers, from oven 1 on

	asked   []int
	current []trace.SpanContext
}

func (b *bakery) Orders(ctx context.Context, shop string) ([]int, error) {
	b.current = append(b.current, trace.SpanContextFromContext(ctx))
	if b.panics {
		panic("the store is broken")
	}
	return b.orders, b.errRead
}

func (b *bakery) Reserve(ctx context.Context, oven, loaves int) error {
	b.current = append(b.current, trace.SpanContextFromContext(ctx))
	b.asked = append(b.asked, oven)
	return b.ovens[oven-1]
}

func TestPlan(t *testing.T) {
	errDisk, errDoor := errors.New("the disk is broken"), errors.New("the door of the oven is stuck")
	for _, tt := range []struct {
		name   string
		store  bakery
		loaves int
		err    error
		spans  []string // in the order of their beginning
		failed []string
		inside []string // the current span at each call of the store
	}{
		{"everything works", bakery{orders: []int{3, 4}, ovens: []error{nil, nil}}, 7, nil,
			[]string{plan, read, reserve}, nil, []string{read, reserve}},
		{"the shop has no orders", bakery{}, 0, nil,
			[]string{plan, read}, nil, []string{read}},
		{"the orders cannot be read", bakery{errRead: errDisk}, 0, errDisk,
			[]string{plan, read}, []string{plan, read}, []string{read}},
		{"the first oven is full", bakery{orders: []int{5}, ovens: []error{ErrFull, nil}}, 5, nil,
			[]string{plan, read, reserve}, nil, []string{read, reserve, reserve}},
		{"every oven is full", bakery{orders: []int{5}, ovens: []error{ErrFull, ErrFull}}, 0, ErrFull,
			[]string{plan, read, reserve}, []string{plan, reserve}, []string{read, reserve, reserve}},
		{"the first oven is broken", bakery{orders: []int{5}, ovens: []error{errDoor, nil}}, 0, errDoor,
			[]string{plan, read, reserve}, []string{plan, reserve}, []string{read, reserve}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			recorder := tracetest.NewSpanRecorder()
			tracer := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)).Tracer("test")
			loaves, err := Plan(t.Context(), tracer, &tt.store, "market square")
			if loaves != tt.loaves || !errors.Is(err, tt.err) || tt.err == nil && err != nil {
				t.Errorf("Plan = %d, %v, want %d, %v", loaves, err, tt.loaves, tt.err)
			}
			checkSpans(t, recorder, tt.spans, tt.failed, tt.err)
			var inside []string
			for _, c := range tt.store.current {
				inside = append(inside, nameOf(recorder, c))
			}
			if !slices.Equal(inside, tt.inside) {
				t.Errorf("the store was called inside the spans %q, want %q", inside, tt.inside)
			}
		})
	}
}

func nameOf(recorder *tracetest.SpanRecorder, c trace.SpanContext) string {
	for _, s := range recorder.Started() {
		if s.SpanContext().SpanID() == c.SpanID() {
			return s.Name()
		}
	}
	return "none"
}

func checkSpans(t *testing.T, recorder *tracetest.SpanRecorder, want, failed []string, why error) {
	t.Helper()
	var started []string
	var top trace.SpanContext
	for _, s := range recorder.Started() {
		started = append(started, s.Name())
		if s.Name() == plan {
			top = s.SpanContext()
		}
	}
	if !slices.Equal(started, want) {
		t.Fatalf("Plan started the spans %q, want %q", started, want)
	}
	ended := map[trace.SpanID]sdktrace.ReadOnlySpan{}
	for _, s := range recorder.Ended() {
		ended[s.SpanContext().SpanID()] = s
	}
	for _, begun := range recorder.Started() {
		s, ok := ended[begun.SpanContext().SpanID()]
		if !ok {
			t.Errorf("Plan is over, and the span %q has not ended, so nobody will ever see it", begun.Name())
			continue
		}
		if s.Name() != plan && s.Parent().SpanID() != top.SpanID() {
			t.Errorf("the span %q is not directly under %q", s.Name(), plan)
		}
		status := s.Status()
		switch isError := status.Code == codes.Error; {
		case isError && !slices.Contains(failed, s.Name()):
			t.Errorf("the work of the span %q ended well, and its status is Error: %q", s.Name(), status.Description)
		case !isError && slices.Contains(failed, s.Name()):
			t.Errorf("the work of the span %q failed, and its status is %v, so nobody who looks for errors finds it", s.Name(), status.Code)
		case isError && !strings.Contains(status.Description, why.Error()):
			t.Errorf("the span %q has the status Error with the description %q, want the text %q in it", s.Name(), status.Description, why)
		case !isError && len(s.Events()) > 0:
			t.Errorf("the work of the span %q ended well, and it has the event %q %v", s.Name(), s.Events()[0].Name, s.Events()[0].Attributes)
		}
	}
}

func TestPanic(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tracer := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)).Tracer("test")
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the store panicked, and the caller of Plan heard nothing of it")
			}
		}()
		Plan(t.Context(), tracer, &bakery{panics: true}, "market square")
	}()
	if started, ended := len(recorder.Started()), len(recorder.Ended()); started != 2 || ended != 2 {
		t.Errorf("the store panicked: %d spans were started and %d have ended, want 2 and 2", started, ended)
	}
}

// Two nights, each with a span of the caller.
func TestTwoNights(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tracer := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)).Tracer("test")
	for range 2 {
		ctx, night := tracer.Start(t.Context(), "night")
		if _, err := Plan(ctx, tracer, &bakery{orders: []int{1}, ovens: []error{nil, nil}}, "harbour"); err != nil {
			t.Fatal(err)
		}
		night.End()
		var own int
		for _, s := range recorder.Ended() {
			if s.Name() == plan && s.Parent().SpanID() == night.SpanContext().SpanID() {
				own++
			}
		}
		if own != 1 {
			t.Errorf("%d spans %q belong to the span of the caller, want 1", own, plan)
		}
	}
}

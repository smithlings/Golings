# The extra pack tracing

Three exercises on following one request through a program and across two services. A log says
what happened in one place. A trace shows how the places belong together and where the time went.
Set the pack up with `go run ./cmd/golings setup tracing`, and start with
`go run ./cmd/golings watch tracing`.

The exercises use [OpenTelemetry](https://opentelemetry.io/docs/languages/go/), version 1.48.0. The spans
stay in the memory of the tests. No service is needed, and nothing is sent anywhere.

| Exercise | What it is about |
| --- | --- |
| 01_bread_for_tomorrow | a span around each piece of work, on every way out |
| 02_borrowed_book | one trace across two services and a goroutine |
| 03_dentist_reminder | what a span may say about a person |

They are for after chapter 18. Below is what they need.

## Spans

A span is one piece of work: a name, a beginning, an end, and the span to which it belongs. All
spans that belong together have the same trace ID.

```go
ctx, span := tracer.Start(ctx, "pack parcel") // a child of the span in ctx, if there is one
defer span.End()

span.SetAttributes(attribute.Int("parcel.items", 3))
```

- The `ctx` that `Start` returns has the new span in it. Whoever gets this `ctx` can begin children of it. With the
  old `ctx`, the next span becomes a sibling.
- A span is handed on when it ends. One that never ends is never seen by anybody.
- `trace.SpanFromContext(ctx)` returns the span in a ctx.

The packages are `go.opentelemetry.io/otel/trace`, `/attribute` and `/codes`.

## Errors

A span does not know how the work went. You tell it:

```go
span.SetStatus(codes.Error, "the printer is out of paper")
span.SetAttributes(attribute.String("error.type", "no_paper"))
```

- Without `SetStatus`, a span counts as one without an error, and nobody finds it by looking for errors.
- `span.RecordError(err)` adds an event with the text of the error. It does not change the status. The
  [conventions](https://github.com/open-telemetry/semantic-conventions/blob/v1.46.0/docs/general/recording-errors.md)
  ask for the status and `error.type`, and for the details in the log. That page is still in development.
- The description of the status may be the text of the error, but only if nothing sensitive can be in it.
- An error that was dealt with, so that the work ended well, does not belong on the span of that work.
- `error.type` has one of a few known words. `_OTHER` is the word for all the rest.

## From one service to the next

The spans of two services belong together only if the second one learns the trace ID and the span ID of
the first. They travel in the header `traceparent`, which is a
[W3C standard](https://www.w3.org/TR/trace-context/):

```go
var propagator = propagation.TraceContext{} // go.opentelemetry.io/otel/propagation

propagator.Inject(ctx, propagation.HeaderCarrier(req.Header))         // the one who asks
ctx := propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)) // the one who answers
```

`Inject` writes the span that is in `ctx`. `Extract` returns a ctx whose next span is a child of that one. If the
header is missing or makes no sense, the next span begins a new trace.

In a real program, a library does this for every request:
[otelhttp](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp). The exercises do it by
hand, so that you see what has to happen.

## Names and attributes

- A name stands for a kind of work: `GET /parcels/{id}`, not `GET /parcels/4711`. Tools group spans by
  name, and with a new name for each customer there is nothing to group. The case goes into an attribute.
- Many people can read traces, and they are kept in other places than your database. What somebody should not read there
  must not get into them: names, addresses, phone numbers, tokens. OpenTelemetry
  [cannot know](https://opentelemetry.io/docs/security/handling-sensitive-data/) what that is in your program.
- A panic is a text too. When a panic passes `defer span.End()`, the SDK adds an event with its text to the span, and the panic
  goes on. `sdktrace.WithoutPanicRecording()`, an option of the provider, switches that off.

## In a real program

- OpenTelemetry has two parts. The API has what you use in the exercises: tracer, span, attributes. The SDK (`otel/sdk`) decides what
  happens to the spans. Libraries should
  [use only the API](https://opentelemetry.io/docs/concepts/instrumentation/libraries/). The program chooses the SDK, once, in
  main. Without an SDK, the calls do nothing.
- A real program sends spans in batches (`sdktrace.WithBatcher`), and not each one when it ends. So main has to call `Shutdown` of the
  provider before it ends, with a time limit. Otherwise the last spans are lost, and those are often the interesting ones.
- Traces cost work and money, and somebody has to look at them. One program with one database is usually served well enough by a good
  log. They pay off when a request goes through several services.

## Looking at traces

The exercises need no viewer. If you want to see spans as bars on a time line, [Jaeger](https://www.jaegertracing.io/)
is one program for that. A program sends its spans there with an exporter of the
[OTLP](https://opentelemetry.io/docs/languages/go/exporters/) kind. We have not tried this here.

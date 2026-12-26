// A dentist's practice sends its patients a text message the day before they come. The messages go through a
// company, the gateway, whose address holds a token. Remind sends one of them, and a span says how it went. The
// spans go to a second company that shows them. Everybody in support can look there, and so can the people at
// that company.
//
// The person in support gets calls such as "the reminder 5512 never came". They need to find that reminder and
// to see what went wrong, and also how many reminders fail with which kind of error. The README of the pack has two
// sections for this, "Errors" and "Names and attributes" (extras/tracing/README.md).
//
// Ask yourself: Who can read each text that this function hands over, and what do they need it for?
//
// Done when: Remind makes one span and returns the same errors as before.
//
//   - Nothing in the span depends on who the patient is or on the token: not the name of the span, not
//     its attributes, events and status. If two calls differ only in the Patient of the Reminder, their spans
//     are the same, apart from IDs and times. So a hash of the phone number will not do either. There are few enough
//     phone numbers to try them all.
//   - The name of the span is the same for every reminder.
//   - The attributes reminder.id and clinic.id hold the two numbers.
//   - When the message could not be sent, the status is Error, and the attribute error.type is
//     "refused" for ErrRefused, "busy" for ErrBusy, "timeout" when ctx ran out of time, and "_OTHER" for the
//     rest. When it was sent, there is no error and no error.type.
//
// A panic of the gateway is not looked at here. The README says what the SDK does with one.
package reminder

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var (
	// ErrRefused means that the gateway does not take this message.
	ErrRefused = errors.New("refused")
	// ErrBusy means that the gateway has too much to do.
	ErrBusy = errors.New("busy")
)

// Patient is somebody who comes tomorrow.
type Patient struct {
	Name, Phone string
}

// Reminder is one message to send.
type Reminder struct {
	ID      int
	Clinic  int
	Patient Patient
	At      time.Time
}

// Gateway sends a text message. Its errors say what it was asked to do.
type Gateway func(ctx context.Context, url, phone, text string) error

// Remind sends a reminder. url is the address of the gateway, with the token. The error is
// for the caller, who may know the patient. The span gets only one word about it.
func Remind(ctx context.Context, tracer trace.Tracer, send Gateway, url string, r Reminder) error {
	ctx, span := tracer.Start(ctx, "send reminder", trace.WithAttributes(
		attribute.Int("reminder.id", r.ID),
		attribute.Int("clinic.id", r.Clinic),
	))
	defer span.End()

	text := fmt.Sprintf("Dear %s, see you tomorrow at %s.", r.Patient.Name, r.At.Format("15:04"))
	if err := send(ctx, url, r.Patient.Phone, text); err != nil {
		span.SetAttributes(attribute.String("error.type", errorType(err)))
		span.SetStatus(codes.Error, "") // the text of err repeats the number and the token
		return fmt.Errorf("remind %s: %w", r.Patient.Name, err)
	}
	return nil
}

func errorType(err error) string {
	switch {
	case errors.Is(err, ErrRefused):
		return "refused"
	case errors.Is(err, ErrBusy):
		return "busy"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	}
	return "_OTHER"
}

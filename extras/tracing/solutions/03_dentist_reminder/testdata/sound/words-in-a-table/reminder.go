// Sound: a table of the known errors. The word stands in the status too, and an event says that a try has failed.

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
		word := errorType(err)
		span.SetAttributes(attribute.String("error.type", word))
		span.AddEvent("gateway said no")
		span.SetStatus(codes.Error, word)
		return fmt.Errorf("remind %s: %w", r.Patient.Name, err)
	}
	return nil
}

var words = []struct {
	err  error
	word string
}{{ErrRefused, "refused"}, {ErrBusy, "busy"}, {context.DeadlineExceeded, "timeout"}}

func errorType(err error) string {
	for _, w := range words {
		if errors.Is(err, w.err) {
			return w.word
		}
	}
	return "_OTHER"
}

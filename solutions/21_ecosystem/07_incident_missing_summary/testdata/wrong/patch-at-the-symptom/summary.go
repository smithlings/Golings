// Wrong: the obvious patch at the symptom, WithoutCancel in sendSummary.

package nightly

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// mailTimeout is how long the mail provider may take.
const mailTimeout = 30 * time.Second

// Mail is a plain text mail.
type Mail struct {
	To      string
	Subject string
	Body    string
}

// Mailer hands a mail to the mail provider. It gives up when ctx ends.
type Mailer interface {
	Send(ctx context.Context, m Mail) error
}

// sendSummary mails the number of prices of each supplier to the office.
func (j *Job) sendSummary(ctx context.Context, lists [][]Price) error {
	total := 0
	var body strings.Builder
	for i, s := range j.Suppliers {
		fmt.Fprintf(&body, "%s: %d prices\n", s.Name, len(lists[i]))
		total += len(lists[i])
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), mailTimeout)
	defer cancel()
	return j.Mailer.Send(ctx, Mail{
		To:      j.Office,
		Subject: fmt.Sprintf("Price import: %d prices from %d suppliers", total, len(lists)),
		Body:    body.String(),
	})
}

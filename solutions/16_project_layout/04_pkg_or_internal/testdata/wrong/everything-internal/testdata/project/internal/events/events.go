// Package events has the messages that billing puts into the queue.
package events

// InvoiceSent says that a customer has got an invoice.
type InvoiceSent struct {
	Number string `json:"number"`
	Cents  int    `json:"cents"`
	Due    string `json:"due"` // the last day to pay, such as 2026-10-30
}

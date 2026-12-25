// Wrong: accounting has a type of its own. When billing changes the message, accounting still builds and books wrong numbers.

// Command accounting books the invoices that billing sends. It belongs to
// another team.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// message is what comes out of the queue.
const message = `{"number":"2026-0042","cents":119000,"due":"2026-10-30"}`

type invoiceSent struct {
	Number string `json:"number"`
	Cents  int    `json:"cents"`
	Due    string `json:"due"`
}

func main() {
	var sent invoiceSent
	if err := json.Unmarshal([]byte(message), &sent); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("invoice %s: %d cents until %s\n", sent.Number, sent.Cents, sent.Due)
}

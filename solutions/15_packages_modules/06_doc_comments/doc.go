// Package backoff computes how long a client should wait between retries
// of a failed request.
//
// The wait doubles with each attempt so that a struggling server gets room
// to recover. Use [Delay] for the default schedule or a [Policy] to set the
// starting wait and a ceiling.
package backoff

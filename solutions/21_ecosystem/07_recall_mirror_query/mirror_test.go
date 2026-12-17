package mirror

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

var errDown = errors.New("mirror down")

type answer struct {
	after time.Duration
	fail  bool
}

func TestFirstReply(t *testing.T) {
	tests := []struct {
		name    string
		answers map[string]answer
		want    string
		wantErr bool
	}{
		{
			name: "quickest wins",
			answers: map[string]answer{
				"eu.mirror.example": {after: 80 * time.Millisecond},
				"us.mirror.example": {after: 20 * time.Millisecond},
				"ap.mirror.example": {after: 150 * time.Millisecond},
			},
			want: "us.mirror.example",
		},
		{
			name: "quickest is down",
			answers: map[string]answer{
				"eu.mirror.example": {after: 10 * time.Millisecond, fail: true},
				"us.mirror.example": {after: 90 * time.Millisecond},
				"ap.mirror.example": {after: 40 * time.Millisecond},
			},
			want: "ap.mirror.example",
		},
		{
			name: "all down",
			answers: map[string]answer{
				"eu.mirror.example": {after: 10 * time.Millisecond, fail: true},
				"us.mirror.example": {after: 30 * time.Millisecond, fail: true},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// synctest runs the clock for us, and fails a test whose
			// goroutines are still blocked when it ends.
			synctest.Test(t, func(t *testing.T) {
				var mirrors []string
				for m := range tt.answers {
					mirrors = append(mirrors, m)
				}
				got, err := FirstReply(t.Context(), mirrors, func(ctx context.Context, m string) (string, error) {
					a := tt.answers[m]
					time.Sleep(a.after)
					if a.fail {
						return "", errDown
					}
					return m, nil
				})
				if tt.wantErr {
					if !errors.Is(err, errDown) {
						t.Errorf("FirstReply = %q, %v; want an error wrapping the mirrors' failure", got, err)
					}
				} else if err != nil || got != tt.want {
					t.Errorf("FirstReply = %q, %v; want %q, nil", got, err, tt.want)
				}

				time.Sleep(time.Second) // let the slower mirrors answer
				synctest.Wait()
				buf := make([]byte, 1<<16)
				stacks := string(buf[:runtime.Stack(buf, true)])
				if n := strings.Count(stacks, ".FirstReply.func"); n > 0 {
					t.Errorf("%d goroutines started by FirstReply are still blocked after it returned", n)
				}
			})
		})
	}
}

// Command try is the last step of setup: a real test of the server.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/smithlings/golings/extras/postgres/internal/pgtest"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	result, err := pgtest.Try(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(result)
}

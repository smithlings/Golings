// Command inventory counts the items named on its command line:
//
//	inventory apple pear apple
package main

import (
	"fmt"
	"os"

	"github.com/acme/inventory/internal/stock"
)

func main() {
	fmt.Print(stock.Report(stock.Count(os.Args[1:])))
}

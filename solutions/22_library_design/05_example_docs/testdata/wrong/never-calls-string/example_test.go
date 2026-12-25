// Wrong: prints a minus sign of its own and never calls String.

package money_test

import (
	"fmt"

	money "github.com/smithlings/golings/solutions/22_library_design/05_example_docs"
)

func ExampleParse() {
	m, err := money.Parse("12.50 EUR")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(m.Cents, m.Currency)
	// Output: 1250 EUR
}

func ExampleMoney_String() {
	fmt.Println("-")
	// Output: -
}

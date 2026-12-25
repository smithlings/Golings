package mail

import "fmt"

func Receipt(to string, items int) string {
	return fmt.Sprintf("To %s: %d items", to, items)
}

// Command server runs the shop.
package main

import (
	"fmt"

	"example.com/shop/api"
	"example.com/shop/catalogue"
)

func main() {
	fmt.Println(api.Server{}, catalogue.Page{})
}

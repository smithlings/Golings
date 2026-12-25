package main

import (
	"flag"
	"fmt"

	"example.org/roman"
)

func main() {
	n := flag.Int("n", 1, "the number to write in Roman numerals")
	flag.Parse()
	fmt.Println(roman.Format(*n))
}

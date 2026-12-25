// Sound: one function, log.Fatal for the complaints, and a list of the lines before the total.

package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("which file?")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	list := ""
	total := 0
	for i, line := range strings.Split(string(data), "\n") {
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		parts := strings.Split(words[0], ":")
		if len(parts) != 2 || len(parts[1]) != 2 {
			log.Fatalf("line %d is no time: %s", i+1, line)
		}
		h, err := strconv.ParseUint(parts[0], 10, 16)
		if err != nil {
			log.Fatalf("line %d: %s: %v", i+1, line, err)
		}
		m, err := strconv.ParseUint(parts[1], 10, 16)
		if err != nil || m > 59 {
			log.Fatalf("line %d: %s: minutes go from 00 to 59", i+1, line)
		}
		total += int(h)*60 + int(m)
		list += fmt.Sprintf("%8s  %s\n", words[0], strings.Join(words[1:], " "))
	}
	fmt.Print(list)
	fmt.Printf("together: %d:%02d\n", total/60, total%60)
}

package ip

import "fmt"

func ExampleIPv4_String() {
	gateway := IPv4{192, 168, 0, 1}
	fmt.Println(gateway)
	fmt.Printf("route via %v\n", gateway)
	// Output:
	// 192.168.0.1
	// route via 192.168.0.1
}

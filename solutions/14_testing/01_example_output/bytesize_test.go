package bytesize

import "fmt"

func ExampleFormat() {
	fmt.Println(Format(512))
	fmt.Println(Format(1536))
	fmt.Println(Format(10 * 1024 * 1024))
	fmt.Println(Format(5_000_000_000))
	// Output:
	// 512 B
	// 1.5 KiB
	// 10.0 MiB
	// 4.7 GiB
}

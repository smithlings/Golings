package c02

func Fill(test func(level float64)) {
	for level := 0.1; level != 1.8; level += 0.1 {
		test(level)
	}
	test(1.8)
}

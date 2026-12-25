package c09

func Discount(prices []int, percent int) {
	for i := range prices {
		prices[i] -= prices[i] * percent / 100
	}
}

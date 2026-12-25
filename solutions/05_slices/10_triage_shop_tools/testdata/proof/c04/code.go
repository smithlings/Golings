package c04

func WithGift(basket []string, gift string) []string {
	return append(basket[:len(basket):len(basket)], gift)
}

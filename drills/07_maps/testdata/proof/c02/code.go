package c02

type Basket struct {
	Crop  string
	Grams int
}

func Harvest(baskets []Basket) map[string]int {
	var total map[string]int
	for _, b := range baskets {
		total[b.Crop] += b.Grams
	}
	return total
}

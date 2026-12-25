package c05

func LateFee(special map[string]int, kind string) int {
	if fee, ok := special[kind]; ok {
		return fee
	}
	return 25
}

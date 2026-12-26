package c08

func Spaced(title string) string {
	out := ""
	for i := 0; i < len(title); i++ {
		if i > 0 {
			out += " "
		}
		out += string(title[i])
	}
	return out
}

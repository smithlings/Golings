package c03

func Shorten(title string) string {
	if len(title) <= 20 {
		return title
	}
	return title[:20] + "..."
}

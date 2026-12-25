package c01

func Announcements(songs []string) []func() string {
	var out []func() string
	var i int
	for i = range songs {
		out = append(out, func() string {
			return "Next: " + songs[i]
		})
	}
	return out
}

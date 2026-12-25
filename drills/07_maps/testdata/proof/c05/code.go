package c05

func VoteCounters(songs int) []func() int {
	counters := make([]func() int, songs)
	votes := 0
	for i := range counters {
		counters[i] = func() int {
			votes++
			return votes
		}
	}
	return counters
}

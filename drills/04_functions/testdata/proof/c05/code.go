package c05

func Interviews(guests []string, call func(guest string) (hangUp func()), talk func(guest string)) {
	for _, guest := range guests {
		hangUp := call(guest)
		defer hangUp()
		talk(guest)
	}
}

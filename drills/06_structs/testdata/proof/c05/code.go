package c05

func Countdown(minutes int, do func(task func()), say func(minutes int)) {
	for minutes > 0 {
		do(func() { say(minutes) })
		minutes--
	}
}

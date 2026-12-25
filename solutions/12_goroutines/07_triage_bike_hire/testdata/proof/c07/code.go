package c07

func CloseDay(report string, save, mail func(string) error) error {
	go mail(report)
	return save(report)
}

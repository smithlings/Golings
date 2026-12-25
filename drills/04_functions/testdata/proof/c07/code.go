package c07

func Broadcast(rooms []string, book func(room string) (giveBack func(), err error), show func()) error {
	for _, room := range rooms {
		giveBack, err := book(room)
		if err != nil {
			return err
		}
		defer giveBack()
	}
	show()
	return nil
}

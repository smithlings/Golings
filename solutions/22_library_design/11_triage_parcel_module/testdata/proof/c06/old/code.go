package parcel

type Carrier interface {
	Name() string
	Price(grams int) (cents int, err error)
}

func Register(c Carrier) string { return c.Name() }

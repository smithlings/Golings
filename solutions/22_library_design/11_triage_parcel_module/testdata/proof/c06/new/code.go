package parcel

type Carrier interface {
	Name() string
	Price(grams int) (cents int, err error)
	MaxGrams() int
}

func Register(c Carrier) string { return c.Name() }

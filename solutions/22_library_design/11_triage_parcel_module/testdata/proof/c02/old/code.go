package parcel

type Quote struct {
	Carrier string `json:"carrier"`
	Weight  int    `json:"weight"`
	Cents   int    `json:"cents"`
}

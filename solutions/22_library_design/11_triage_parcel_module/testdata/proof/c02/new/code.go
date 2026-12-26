package parcel

type Quote struct {
	Carrier string `json:"carrier"`
	Weight  int    `json:"weight_grams"`
	Cents   int    `json:"cents"`
}

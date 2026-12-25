package parcel

import "net/http"

type Client struct {
	Key string
}

func (c Client) http() *http.Client {
	return &http.Client{}
}

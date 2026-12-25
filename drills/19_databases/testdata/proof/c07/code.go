package c07

import "sync"

type Album struct {
	mu    sync.RWMutex
	small map[string][]byte
}

func (a *Album) Small(file string, shrink func(string) []byte) []byte {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if pic, ok := a.small[file]; ok {
		return pic
	}
	pic := shrink(file)
	a.small[file] = pic
	return pic
}

func NewAlbum() *Album { return &Album{small: map[string][]byte{}} }

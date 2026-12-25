package before

import "errors"

type Port struct{ Name string }

var ports = map[string]Port{"Hull": {"Hull"}}

var ErrNoPort = errors.New("no such port")

func Find(name string) (Port, error) {
	p, ok := ports[name]
	if !ok {
		return Port{}, ErrNoPort
	}
	return p, nil
}

package c04

import "fmt"

func Show(songs []string, play func(string) error, log func(string)) (played int, err error) {
	defer func() { log(fmt.Sprintf("%d songs played", played)) }()
	for _, song := range songs {
		if err := play(song); err != nil {
			return played, err
		}
		played++
	}
	return played, nil
}

package c08

import (
	"fmt"
	"os"
	"path/filepath"
)

func Archive(dir string, readings <-chan Reading) error {
	for r := range readings {
		path := filepath.Join(dir, r.Station+".csv")
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		if _, err := fmt.Fprintf(f, "%d,%.1f\n", r.Unix, r.Celsius); err != nil {
			return err
		}
	}
	return nil
}

type Reading struct {
	Station string
	Unix    int64
	Celsius float64
}

package c02

import (
	"fmt"
	"os"
)

func TotalWeight(slips []string) (int, error) {
	total := 0
	for _, slip := range slips {
		err := func() error {
			f, err := os.Open(slip)
			if err != nil {
				return err
			}
			defer f.Close()
			var kilos int
			if _, err := fmt.Fscan(f, &kilos); err != nil {
				return fmt.Errorf("%s: %w", slip, err)
			}
			total += kilos
			return nil
		}()
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}

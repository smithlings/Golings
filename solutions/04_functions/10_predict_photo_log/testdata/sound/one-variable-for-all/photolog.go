// Sound: the counter is the index too, and the error goes to the caller as it is.

package photolog

import (
	"fmt"
	"time"
)

func Copy(photos []string, copyOne func(photo string) error, clock func() time.Time, writeLine func(line string)) (err error) {
	start, copied := clock(), 0
	defer func() { writeLine(fmt.Sprintf("%d photos in %v", copied, clock().Sub(start))) }()
	for ; copied < len(photos); copied++ {
		if err = copyOne(photos[copied]); err != nil {
			return err
		}
	}
	return nil
}

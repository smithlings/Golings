// Sound: the clerk hands the answer over, or sees that the customer has left

package latequote

func (d *Desk) clerk(lookup func(product string) int) {
	for q := range d.questions {
		price := lookup(q.product)
		select {
		case q.answer <- price:
		case <-q.left:
		}
	}
}

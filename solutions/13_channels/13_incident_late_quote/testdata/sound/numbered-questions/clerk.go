// Sound: every question has a number, and Ask drops an answer with another one.

package latequote

// clerk takes one question after the other, until the desk closes.
func (d *Desk) clerk(lookup func(product string) int) {
	for q := range d.questions {
		d.answers <- answer{q.n, lookup(q.product)}
	}
}

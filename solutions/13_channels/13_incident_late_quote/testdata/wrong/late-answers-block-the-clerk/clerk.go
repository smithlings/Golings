// Wrong: when several customers left at once, the clerk waits to give a late answer, and Ask waits for the clerk.

package latequote

// clerk takes one question after the other, until the desk closes.
func (d *Desk) clerk(lookup func(product string) int) {
	for q := range d.questions {
		d.answers <- answer{q.n, lookup(q.product)}
	}
}

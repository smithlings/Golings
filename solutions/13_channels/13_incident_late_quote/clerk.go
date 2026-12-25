package latequote

// clerk takes one question after the other, until the desk closes.
func (d *Desk) clerk(lookup func(product string) int) {
	for q := range d.questions {
		q.answer <- lookup(q.product)
	}
}

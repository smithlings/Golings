package latequote

// clerk takes one question after the other, until the desk closes.
func (d *Desk) clerk(lookup func(product string) int) {
	for product := range d.questions {
		d.answers <- answer{product, lookup(product)}
	}
}

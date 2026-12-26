package c02

type Recorder struct {
	Readings [][]byte
}

func (r *Recorder) Write(p []byte) (int, error) {
	r.Readings = append(r.Readings, p)
	return len(p), nil
}

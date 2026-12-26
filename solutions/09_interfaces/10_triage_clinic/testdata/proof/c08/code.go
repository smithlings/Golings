package c08

type Recorder struct {
	Readings []string
}

func (r *Recorder) Write(p []byte) (int, error) {
	r.Readings = append(r.Readings, string(p))
	return len(p), nil
}

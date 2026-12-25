package c06

import "testing"

// both lets two printers call Next so that each has read the queue before
// either cuts it. Then the first one finishes, and after it the second.
func both(files ...string) (first, second string, panicked bool) {
	reading, goOn := make(chan bool), make(chan bool)
	q := &Queue{files: files, log: func(string) {
		reading <- true
		<-goOn
	}}
	type result struct {
		file     string
		panicked bool
	}
	results := make(chan result)
	for range 2 {
		go func() {
			var r result
			defer func() {
				r.panicked = recover() != nil
				results <- r
			}()
			r.file, _ = q.Next()
		}()
	}
	<-reading
	<-reading
	goOn <- true
	a := <-results
	goOn <- true
	b := <-results
	return a.file, b.file, a.panicked || b.panicked
}

func TestSameFileTwice(t *testing.T) {
	first, second, panicked := both("a.jpg", "b.jpg", "c.jpg")
	if first != "a.jpg" || second != "a.jpg" || panicked {
		t.Errorf("got %q and %q, panic %v, want a.jpg twice", first, second, panicked)
	}
}

func TestOneFileLeft(t *testing.T) {
	if _, _, panicked := both("a.jpg"); !panicked {
		t.Error("no panic")
	}
}

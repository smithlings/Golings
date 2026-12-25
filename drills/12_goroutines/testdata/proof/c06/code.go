package c06

type Queue struct {
	files []string
	log   func(file string)
}

func (q *Queue) Next() (file string, ok bool) {
	if len(q.files) == 0 {
		return "", false
	}
	file = q.files[0]
	q.log(file)
	q.files = q.files[1:]
	return file, true
}

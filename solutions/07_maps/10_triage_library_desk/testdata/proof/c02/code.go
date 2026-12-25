package c02

type Loan struct {
	Reader, Title string
}

func ByReader(loans []Loan) map[string][]string {
	titles := make(map[string][]string)
	for _, loan := range loans {
		titles[loan.Reader] = append(titles[loan.Reader], loan.Title)
	}
	return titles
}

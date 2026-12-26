package c06

type Printer interface {
	Print(files []string, printed func(file string, sheets int))
}

func Sheets(p Printer, files []string, show func(soFar int)) int {
	total := 0
	p.Print(files, func(file string, sheets int) {
		soFar := total + sheets
		show(soFar)
		total = soFar
	})
	return total
}

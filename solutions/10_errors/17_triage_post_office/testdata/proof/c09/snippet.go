package c09

func Nearest(offices map[string]string, code string) string {
	if len(code) != 5 {
		panic("bad post code: " + code)
	}
	office, ok := offices[code[:3]]
	if !ok {
		panic("no office for " + code)
	}
	return office
}

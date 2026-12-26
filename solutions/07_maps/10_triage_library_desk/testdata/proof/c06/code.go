package c06

func ByExtension(staff map[string]string) map[string]string {
	names := make(map[string]string, len(staff))
	for name, extension := range staff {
		names[extension] = name
	}
	return names
}

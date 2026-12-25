package c06

func PlateCard(plate string) string {
	if len(plate) > 8 {
		plate = plate[:8]
	}
	return plate
}

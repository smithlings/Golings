package c04

type Visit interface {
	Patient() string
}

func Fee(visit Visit) int {
	switch v := visit.(type) {
	case Checkup:
		return 4000
	case Vaccination:
		return 1500 + v.VaccineCents
	}
	return 0
}

type Checkup struct{ Name string }

func (c Checkup) Patient() string { return c.Name }

type Vaccination struct {
	Name         string
	VaccineCents int
}

func (v Vaccination) Patient() string { return v.Name }

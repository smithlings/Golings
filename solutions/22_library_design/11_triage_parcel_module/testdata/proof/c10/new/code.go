package parcel

func Check(label string) *DigitError {
	if want := digit(label); label[len(label)-1] != want {
		return &DigitError{Want: want}
	}
	return nil
}

type DigitError struct {
	Want byte
}

func (e *DigitError) Error() string { return "check digit should be " + string(e.Want) }

// digit works out the check digit from the digits before it.
func digit(label string) byte {
	sum := 0
	for i := range len(label) - 1 {
		sum += int(label[i] - '0')
	}
	return byte('0' + sum%10)
}

package c03

import "errors"

func Ready(address, content string, cents int) error {
	var errs []error
	if address == "" {
		errs = append(errs, errors.New("the address is missing"))
	}
	if content == "" {
		errs = append(errs, errors.New("say what is in it"))
	}
	if cents < 0 {
		errs = append(errs, errors.New("the value is below 0"))
	}
	return errors.Join(errs...)
}

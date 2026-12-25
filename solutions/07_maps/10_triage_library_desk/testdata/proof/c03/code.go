package c03

import "fmt"

type Loan struct {
	Title    string
	Renewals int
}

func Renew(loans map[string]Loan, barcode string) error {
	loan, ok := loans[barcode]
	if !ok {
		return fmt.Errorf("renew %s: not on loan", barcode)
	}
	if loan.Renewals >= 3 {
		return fmt.Errorf("renew %s: already renewed three times", barcode)
	}
	loan.Renewals++
	return nil
}

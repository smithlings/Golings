package c10

import "fmt"

type Loan struct {
	Title    string
	Renewals int
}

func (l *Loan) Renew() error {
	if l.Renewals >= 3 {
		return fmt.Errorf("%s: already renewed three times", l.Title)
	}
	l.Renewals++
	return nil
}

func RenewAtDesk(loans map[string]Loan, barcode string) error {
	loan, ok := loans[barcode]
	if !ok {
		return fmt.Errorf("%s: not on loan", barcode)
	}
	return loan.Renew()
}

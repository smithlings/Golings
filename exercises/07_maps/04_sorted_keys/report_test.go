package report

import "testing"

func TestReportIsSorted(t *testing.T) {
	counts := map[string]int{"GET": 120, "POST": 31, "DELETE": 2, "PUT": 9, "PATCH": 4, "HEAD": 7}
	want := "DELETE=2\nGET=120\nHEAD=7\nPATCH=4\nPOST=31\nPUT=9\n"
	for range 20 {
		if got := Report(counts); got != want {
			t.Fatalf("Report =\n%s\nwant\n%s(sorted by key, every time)", got, want)
		}
	}
}

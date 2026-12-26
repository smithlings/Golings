package c06

import (
	"fmt"
	"net/http"
	"time"

	parcels "github.com/smithlings/golings/solutions/27_beyond_rest/01_first_call"
)

type Shop struct{ depot parcels.ParcelsClient }

func (s *Shop) Track() http.Handler {
	track := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		number := r.PathValue("number")
		reply, err := s.depot.Locate(r.Context(), &parcels.LocateRequest{Number: number})
		if err != nil {
			http.Error(w, "the depot does not answer", http.StatusBadGateway)
			return
		}
		fmt.Fprintf(w, "%s, %d days left", reply.GetCity(), reply.GetDaysLeft())
	})
	return http.TimeoutHandler(track, 2*time.Second, "the depot is slow")
}

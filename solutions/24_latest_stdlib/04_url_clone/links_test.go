package links

import (
	"net/url"
	"testing"
)

func TestPageLinkDoesNotTouchBase(t *testing.T) {
	base, _ := url.Parse("https://api.example.com/v1/invoices")
	first := PageLink(base, 1)
	second := PageLink(base, 2)

	if got := first.String(); got != "https://api.example.com/v1/invoices?page=1&per_page=50" {
		t.Errorf("PageLink(base, 1) = %s after a second call. The two links share one URL", got)
	}
	if got := second.String(); got != "https://api.example.com/v1/invoices?page=2&per_page=50" {
		t.Errorf("PageLink(base, 2) = %s", got)
	}
	if base.RawQuery != "" {
		t.Errorf("base was changed to %s. Clone it before setting the query", base)
	}
	if defaultQuery.Has("page") {
		t.Errorf("defaultQuery now has page=%s. Clone the shared url.Values too", defaultQuery.Get("page"))
	}
}

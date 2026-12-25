package c06

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
)

func TestWhoSetsTheHeaderDecides(t *testing.T) {
	app := httptest.NewServer(StaffOnly(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})))
	defer app.Close()
	target, err := url.Parse(app.URL)
	if err != nil {
		t.Fatal(err)
	}
	// The proxy replaces whatever the visitor claims with the address it sees.
	proxy := httptest.NewServer(&httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(target)
		p.Out.Header.Set("X-Real-IP", "203.0.113.9")
	}})
	defer proxy.Close()

	for _, tt := range []struct {
		name, url string
		want      int
	}{
		{"straight to the server", app.URL, http.StatusOK},
		{"through the proxy", proxy.URL, http.StatusForbidden},
	} {
		req, err := http.NewRequest("GET", tt.url, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Real-IP", "10.0.0.1") // a visitor who lies
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tt.want {
			t.Errorf("%s: %d, want %d", tt.name, resp.StatusCode, tt.want)
		}
	}
}

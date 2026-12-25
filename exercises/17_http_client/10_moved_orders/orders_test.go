package orders

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var tuesday = Order{Day: "Tuesday", Sacks: 12}

// mill is the order system. Like many websites, it also has a page for people,
// and answers a GET with 200.
type mill struct {
	*httptest.Server
	requests []string // what arrived, such as "POST with 30 bytes"
	orders   []Order
	cookie   string // of the last request
}

func newMill(t *testing.T) *mill {
	m := &mill{}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		m.cookie = r.Header.Get("Cookie")
		m.requests = append(m.requests, fmt.Sprintf("%s with %d bytes", r.Method, len(body)))
		if r.Method != http.MethodPost {
			io.WriteString(w, "Welcome to the mill. Send us your order.")
			return
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("the order arrived with the Content-Type %q, want application/json", got)
		}
		var o Order
		if err := json.Unmarshal(body, &o); err != nil {
			http.Error(w, "this is not an order", http.StatusBadRequest)
			return
		}
		m.orders = append(m.orders, o)
	}))
	t.Cleanup(m.Close)
	return m
}

// oldAddress answers every request with a redirect.
func oldAddress(t *testing.T, code int, to string) *httptest.Server {
	s := httptest.NewServer(http.RedirectHandler(to, code))
	t.Cleanup(s.Close)
	return s
}

func TestNoRedirect(t *testing.T) {
	m := newMill(t)
	if err := Submit(t.Context(), &http.Client{}, m.URL, tuesday); err != nil {
		t.Errorf("the mill took the order, and Submit returned: %v", err)
	}
	if len(m.orders) != 1 || m.orders[0] != tuesday {
		t.Errorf("the mill has the orders %+v, want %+v once", m.orders, tuesday)
	}
}

func TestMovedAndOrderIsNotTaken(t *testing.T) {
	for _, code := range []int{301, 302, 303} {
		m := newMill(t)
		to := m.URL + "/orders"
		err := Submit(t.Context(), &http.Client{}, oldAddress(t, code, to).URL, tuesday)
		if err == nil {
			t.Errorf("the old address answered %d: Submit returned nil, the new address got %q, and the mill has %d orders", code, m.requests, len(m.orders))
			continue
		}
		if !errors.Is(err, ErrMoved) || !strings.Contains(err.Error(), to) {
			t.Errorf("the old address answered %d: Submit returned %q, want an error that wraps ErrMoved and contains %s", code, err, to)
		}
	}
}

// The new address may be given without the host, and it may come at the second step.
func TestNewAddressIsCompleteInTheError(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/orders", http.RedirectHandler("/v2/orders", http.StatusMovedPermanently))
	mux.HandleFunc("/v2/orders", func(http.ResponseWriter, *http.Request) {})
	s := httptest.NewServer(mux)
	defer s.Close()
	to := s.URL + "/v2/orders"
	for name, url := range map[string]string{
		"301 with Location: /v2/orders":                       s.URL + "/orders",
		"308, and the next one 301 with Location: /v2/orders": oldAddress(t, 308, s.URL+"/orders").URL,
	} {
		err := Submit(t.Context(), &http.Client{}, url, tuesday)
		if !errors.Is(err, ErrMoved) || !strings.Contains(err.Error(), to) {
			t.Errorf("the old address answered %s: Submit returned %v, want an error that wraps ErrMoved and contains %s", name, err, to)
		}
	}
}

// The new address is not ready yet, or it sends visitors on to a page of its own.
func TestFirstNewAddressIsInTheError(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	for _, code := range []int{301, 302, 303} {
		for name, to := range map[string]string{
			"where no server is running":     closed.URL + "/orders",
			"which answers 302 to a visitor": oldAddress(t, 302, newMill(t).URL+"/welcome").URL + "/orders",
			"which answers 404 to a visitor": missing(t) + "/orders",
		} {
			err := Submit(t.Context(), &http.Client{}, oldAddress(t, code, to).URL, tuesday)
			if !errors.Is(err, ErrMoved) || !strings.Contains(err.Error(), to) {
				t.Errorf("the old address answered %d with a new one %s: Submit returned %v, want an error that wraps ErrMoved and contains %s", code, name, err, to)
			}
		}
	}
}

func missing(t *testing.T) string {
	s := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(s.Close)
	return s.URL
}

func TestMovedAndOrderIsSentAgain(t *testing.T) {
	for _, code := range []int{307, 308} {
		m := newMill(t)
		// The old address, then one more on the way.
		between := oldAddress(t, code, m.URL)
		err := Submit(t.Context(), &http.Client{}, oldAddress(t, code, between.URL).URL, tuesday)
		if err != nil {
			t.Errorf("the old address answered %d: Submit returned %v, want nil", code, err)
		}
		if len(m.orders) != 1 || m.orders[0] != tuesday {
			t.Errorf("the old address answered %d: the new address got %q, and the mill has the orders %+v, want %+v once", code, m.requests, m.orders, tuesday)
		}
	}
}

func TestOtherAnswers(t *testing.T) {
	for _, code := range []int{503, 404, 204, 301, 308} { // a redirect without an address, too
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
		}))
		err := Submit(t.Context(), &http.Client{}, s.URL, tuesday)
		if err == nil || !strings.Contains(err.Error(), fmt.Sprint(code)) {
			t.Errorf("the mill answered %d without a Location, and Submit returned %v, want an error that mentions %d", code, err, code)
		}
		s.Close()
	}
}

// Two addresses that point at each other. The test ends the circle after 50
// requests.
func TestCircle(t *testing.T) {
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n++; n < 50 {
			http.Redirect(w, r, r.URL.Path, http.StatusTemporaryRedirect)
		}
	}))
	defer s.Close()
	err := Submit(t.Context(), &http.Client{}, s.URL, tuesday)
	if err == nil || n > 11 {
		t.Errorf("the redirects led in a circle: Submit sent the order %d times and returned %v, want at most 11 times and an error", n, err)
	}
}

// watch is a Transport that looks at the client while a request is under way.
type watch func()

func (w watch) RoundTrip(r *http.Request) (*http.Response, error) {
	w()
	return http.DefaultTransport.RoundTrip(r)
}

func TestClientStaysAsItIs(t *testing.T) {
	m := newMill(t)
	client := &http.Client{}
	requests, changed := 0, false
	client.Transport = watch(func() {
		requests++
		changed = changed || client.CheckRedirect != nil
	})
	Submit(t.Context(), client, oldAddress(t, 308, m.URL).URL, tuesday)
	if requests != 2 {
		t.Errorf("the client has a Transport, and it saw %d requests, want 2", requests)
	}
	if client.CheckRedirect != nil {
		t.Error("Submit set CheckRedirect on the client it was given, so every other request with this client now treats redirects differently")
	} else if changed {
		t.Error("while Submit was running, the client it was given had another CheckRedirect, and other parts of the program may send a request just then")
	}
}

func TestSettingsOfTheClientCount(t *testing.T) {
	m := newMill(t)

	jar, _ := cookiejar.New(nil)
	at, _ := url.Parse(m.URL)
	jar.SetCookies(at, []*http.Cookie{{Name: "bakery", Value: "7"}})
	Submit(t.Context(), &http.Client{Jar: jar}, m.URL, tuesday)
	if m.cookie != "bakery=7" {
		t.Errorf("the client has a Jar with the cookie bakery=7, and the mill got the cookie %q", m.cookie)
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(time.Second) }))
	defer slow.Close()
	if err := Submit(t.Context(), &http.Client{Timeout: 50 * time.Millisecond}, slow.URL, tuesday); err == nil {
		t.Error("the client has a Timeout of 50ms, the mill needed a second, and Submit returned nil, want an error")
	}

	stay := errors.New("this program does not go to other addresses")
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return stay }}
	orders := len(m.orders)
	err := Submit(t.Context(), client, oldAddress(t, 308, m.URL).URL, tuesday)
	if !errors.Is(err, stay) || len(m.orders) != orders {
		t.Errorf("the client has a CheckRedirect that refuses every redirect, and the old address answered 308: Submit returned %v, and the new address got %d orders, want the error of CheckRedirect and none", err, len(m.orders)-orders)
	}
	for _, code := range []int{301, 302, 303} {
		to := m.URL + "/orders"
		err := Submit(t.Context(), client, oldAddress(t, code, to).URL, tuesday)
		if !errors.Is(err, ErrMoved) || !strings.Contains(err.Error(), to) {
			t.Errorf("the client has a CheckRedirect that refuses every redirect, and the old address answered %d: Submit returned %v, want an error that wraps ErrMoved and contains %s", code, err, to)
		}
	}
}

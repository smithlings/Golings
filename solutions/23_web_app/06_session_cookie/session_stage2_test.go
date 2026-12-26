//go:build stage2

// Stage 2 of 2. A stolen session ID works for ever, and that is too long.
//
//   - A session that has not been used for 30 minutes is over: GET /me gets
//     401. Each use starts the 30 minutes again.
//   - A session is over 12 hours after the login, however much it is used.
//   - A session that is over stays over, also when its cookie is sent again.
//   - A login always gets a new ID, and ends the session whose cookie the
//     browser sent along. Otherwise someone who planted that cookie in the
//     browser is signed in too.
//   - Other sessions go on, also those of the same user on another device. A
//     login with a wrong password ends nothing.
//
// A session that nobody uses again stays in the map for ever, because nothing
// looks at it. A real server also sweeps the map from time to time. You do not
// have to do that here.
//
// The tests run in synctest, so time.Now is all the clock you need.

package sessioncookie

import (
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const graceLogin = "user=grace&password=hopper"

func wantMe(t *testing.T, app http.Handler, c *http.Cookie, status int, when string) {
	t.Helper()
	if rec := doRequest(app, "GET", "/me", "", c); rec.Code != status {
		t.Errorf("GET /me %s: status %d, want %d", when, rec.Code, status)
	}
}

func TestSessionEndsWhenUnused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := newTestApp()
		c := cookieFromLogin(t, doRequest(app, "POST", "/login", graceLogin))
		time.Sleep(29 * time.Minute)
		wantMe(t, app, c, http.StatusOK, "29 minutes after the login")
		time.Sleep(29 * time.Minute)
		wantMe(t, app, c, http.StatusOK, "29 minutes after the last use")
		time.Sleep(31 * time.Minute)
		wantMe(t, app, c, http.StatusUnauthorized, "31 minutes after the last use")
		wantMe(t, app, c, http.StatusUnauthorized, "a second time with a session that is over")
	})
}

func TestSessionEndsAfter12Hours(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := newTestApp()
		c := cookieFromLogin(t, doRequest(app, "POST", "/login", graceLogin))
		start := time.Now()
		for time.Since(start) < 11*time.Hour+40*time.Minute {
			time.Sleep(20 * time.Minute)
			if rec := doRequest(app, "GET", "/me", "", c); rec.Code != http.StatusOK {
				t.Fatalf("GET /me every 20 minutes: status %d after %v, want 200 for 12 hours", rec.Code, time.Since(start))
			}
		}
		time.Sleep(21 * time.Minute)
		wantMe(t, app, c, http.StatusUnauthorized, "12 hours and 1 minute after the login, with a use every 20 minutes")
	})
}

func TestLoginEndsTheOldSession(t *testing.T) {
	app := newTestApp()
	phone := cookieFromLogin(t, doRequest(app, "POST", "/login", graceLogin))
	planted := cookieFromLogin(t, doRequest(app, "POST", "/login", "user=linus&password=torvalds"))

	if rec := doRequest(app, "POST", "/login", "user=grace&password=babbage", planted); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong password with a session cookie: status %d, want 401", rec.Code)
	}
	wantMe(t, app, planted, http.StatusOK, "after a login that failed")

	fresh := cookieFromLogin(t, doRequest(app, "POST", "/login", graceLogin, planted))
	if fresh.Value == planted.Value {
		t.Errorf("the login kept the session ID %q that the browser sent, want a new one", fresh.Value)
	}
	wantMe(t, app, fresh, http.StatusOK, "with the new session")
	wantMe(t, app, planted, http.StatusUnauthorized, "with the session that the browser had before the login")
	wantMe(t, app, phone, http.StatusOK, "with grace's session on another device")
}

func TestOneSessionInManyTabs(t *testing.T) {
	app := newTestApp()
	c := cookieFromLogin(t, doRequest(app, "POST", "/login", graceLogin))
	var tabs sync.WaitGroup
	for range 20 {
		tabs.Go(func() { wantMe(t, app, c, http.StatusOK, "from 20 tabs at once") })
	}
	tabs.Wait()
}

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Idle sessions end, active ones are kept alive (module section 9).
func TestSessionIdleExpiry(t *testing.T) {
	old := sessionTTL
	sessionTTL = 150 * time.Millisecond
	defer func() { sessionTTL = old }()

	rec := httptest.NewRecorder()
	startSession(rec, Session{UserID: 1, Username: "u", Role: "staff"})
	cookie := rec.Result().Cookies()[0]
	req := func() *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(cookie)
		return r
	}

	// Activity every 100ms keeps the session alive well past one TTL (300ms total).
	for i := 0; i < 3; i++ {
		time.Sleep(100 * time.Millisecond)
		if _, ok := currentSession(req()); !ok {
			t.Fatalf("active session expired after %d requests", i)
		}
	}
	// Idle for longer than the TTL: forgotten.
	time.Sleep(250 * time.Millisecond)
	if _, ok := currentSession(req()); ok {
		t.Fatal("idle session should have expired")
	}
}

// Every session gets its own secret CSRF token.
func TestSessionHasUniqueCSRFToken(t *testing.T) {
	a := startSession(httptest.NewRecorder(), Session{UserID: 1})
	b := startSession(httptest.NewRecorder(), Session{UserID: 1})
	if len(a.CSRF) < 32 || a.CSRF == b.CSRF {
		t.Fatalf("CSRF tokens must be long and unique: %q %q", a.CSRF, b.CSRF)
	}
}

func TestCSRFOK(t *testing.T) {
	s := Session{CSRF: "secret-token"}
	cases := []struct {
		name   string
		method string
		header string
		want   bool
	}{
		{"GET needs no token", "GET", "", true},
		{"POST without token", "POST", "", false},
		{"POST wrong token", "POST", "nope", false},
		{"POST right token", "POST", "secret-token", true},
		{"DELETE without token", "DELETE", "", false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/x", nil)
		if c.header != "" {
			r.Header.Set("X-CSRF-Token", c.header)
		}
		if got := csrfOK(r, s); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// 5 failures per window, then blocked; reset clears; the window expires.
func TestLimiter(t *testing.T) {
	l := newLimiter(5, 200*time.Millisecond)
	for i := 0; i < 5; i++ {
		if l.blocked("ip") != 0 {
			t.Fatalf("blocked too early after %d failures", i)
		}
		l.fail("ip")
	}
	if l.blocked("ip") <= 0 {
		t.Fatal("sixth attempt must be blocked")
	}
	if l.blocked("other-ip") != 0 {
		t.Fatal("limit is per client")
	}
	l.reset("ip")
	if l.blocked("ip") != 0 {
		t.Fatal("reset should unblock")
	}
	for i := 0; i < 5; i++ {
		l.fail("ip")
	}
	time.Sleep(250 * time.Millisecond)
	if l.blocked("ip") != 0 {
		t.Fatal("failures should age out of the window")
	}
}

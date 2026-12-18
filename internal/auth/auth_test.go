package auth

import (
	"net/http/httptest"
	"testing"
)

func TestHeaderOnlyFromTrustedPeers(t *testing.T) {
	h := &Header{Header: "X-Forwarded-Email", Trusted: Loopback}
	cases := []struct {
		remote, value string
		email         string
		err           bool
	}{
		{"127.0.0.1:5000", "Boss@Example.org", "boss@example.org", false},
		{"[::1]:5000", "a@b.c", "a@b.c", false},
		{"[::ffff:127.0.0.1]:5000", "a@b.c", "a@b.c", false},
		{"192.0.2.1:5000", "a@b.c", "", false}, // not a proxy: header ignored
		{"10.0.0.5:1", "a@b.c", "", false},
		{"127.0.0.1:5000", "", "", false},
		{"127.0.0.1:5000", "a@b.c, d@e.f", "", true},
		{"127.0.0.1:5000", "not an address", "", true},
		{"garbage", "a@b.c", "", false},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.value != "" {
			r.Header.Set("X-Forwarded-Email", c.value)
		}
		id, err := h.Identity(r)
		if (err != nil) != c.err || (id == nil) != (c.email == "") || (id != nil && id.Email != c.email) {
			t.Errorf("%s %q: %+v %v", c.remote, c.value, id, err)
		}
	}
}

func TestChainStopsOnError(t *testing.T) {
	bad := &Header{Header: "X-A", Trusted: Loopback}
	good := &Header{Header: "X-B", Trusted: Loopback}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:1"
	r.Header.Set("X-A", "nonsense")
	r.Header.Set("X-B", "ok@example.org")
	if id, err := (Chain{bad, good}).Identity(r); err == nil || id != nil {
		t.Errorf("a bad credential must not fall through: %+v %v", id, err)
	}
	r.Header.Del("X-A")
	if id, err := (Chain{bad, good}).Identity(r); err != nil || id == nil || id.Email != "ok@example.org" {
		t.Errorf("%+v %v", id, err)
	}
}

func TestParsePrefixes(t *testing.T) {
	if p, err := ParsePrefixes([]string{"127.0.0.1", "10.1.2.3/8", "::1"}); err != nil || len(p) != 3 || p[1].String() != "10.0.0.0/8" {
		t.Errorf("%v %v", p, err)
	}
	for _, bad := range []string{"0.0.0.0/0", "::/0", "nope", "10.0.0.0/33", ""} {
		if _, err := ParsePrefixes([]string{bad}); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}

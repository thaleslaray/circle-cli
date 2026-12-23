package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultHTTPAddrIsLoopback(t *testing.T) {
	if !isLoopbackAddr(defaultHTTPAddr) {
		t.Fatalf("default %q must be loopback", defaultHTTPAddr)
	}
}

func TestCheckHTTPConfig(t *testing.T) {
	long := "0123456789abcdef0123456789abcdef"
	cases := []struct {
		addr, token string
		ok          bool
	}{
		{"127.0.0.1:7777", "", true},
		{"localhost:7777", "", true},
		{"[::1]:7777", "", true},
		{":7777", "", false},
		{"0.0.0.0:7777", "", false},
		{"[::]:7777", "", false},
		{"192.168.0.10:7777", "", false},
		{"example.com:7777", "", false},
		{"garbage", "", false},
		{":7777", "short", false},
		{":7777", long, true},
		{"127.0.0.1:7777", "short", false},
	}
	for _, c := range cases {
		if err := checkHTTPConfig(c.addr, c.token); (err == nil) != c.ok {
			t.Errorf("checkHTTPConfig(%q, len %d) = %v, want ok=%v", c.addr, len(c.token), err, c.ok)
		}
	}
}

func TestGuard(t *testing.T) {
	token := "0123456789abcdef0123456789abcdef"
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	cases := []struct {
		name, token, host, origin, auth string
		want                            int
	}{
		{"loopback without token", "", "127.0.0.1:7777", "", "", 200},
		{"local origin", "", "localhost:7777", "http://localhost:3000", "", 200},
		{"dns rebinding host", "", "evil.example.com:7777", "", "", 403},
		{"foreign origin", "", "127.0.0.1:7777", "https://evil.example.com", "", 403},
		{"null origin", "", "127.0.0.1:7777", "null", "", 403},
		{"token missing", token, "mcp.example.com", "", "", 401},
		{"token wrong", token, "mcp.example.com", "", "Bearer nope", 401},
		{"token without scheme", token, "mcp.example.com", "", token, 401},
		{"token right", token, "mcp.example.com", "", "Bearer " + token, 200},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		r.Host = c.host
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		if c.auth != "" {
			r.Header.Set("Authorization", c.auth)
		}
		w := httptest.NewRecorder()
		guard(c.token, next).ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, w.Code, c.want)
		}
	}
}

// Copyright 2026 thaleslaray and contributors. Licensed under Apache-2.0. See LICENSE.
// Hand-written: access control for the streamable HTTP transport.

package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/server"
)

// httpTokenEnv holds the bearer token HTTP clients must send. The server runs
// with the owner's Circle API token, so whoever reaches it can act as the owner.
const httpTokenEnv = "CIRCLE_MCP_HTTP_TOKEN"

const minHTTPTokenLen = 32

// isLoopbackHost accepts only "localhost" and loopback IPs.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// isLoopbackAddr reports whether a listen address stays on this machine.
// An empty host (":7777") listens on every interface, so it does not.
func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	return err == nil && isLoopbackHost(host)
}

func checkHTTPConfig(addr, token string) error {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return fmt.Errorf("invalid --addr %q: %w", addr, err)
	}
	if token != "" && len(token) < minHTTPTokenLen {
		return fmt.Errorf("%s must have at least %d characters", httpTokenEnv, minHTTPTokenLen)
	}
	if token == "" && !isLoopbackAddr(addr) {
		return errors.New("listening outside 127.0.0.1 requires " + httpTokenEnv + " (try: openssl rand -hex 32)")
	}
	return nil
}

// guard requires the bearer token when one is set. Without a token the server is
// loopback only, and Host and Origin must be local too, which blocks web pages
// that reach 127.0.0.1 through the browser (DNS rebinding).
func guard(token string, next http.Handler) http.Handler {
	want := sha256.Sum256([]byte("Bearer " + token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" {
			got := sha256.Sum256([]byte(r.Header.Get("Authorization")))
			if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		} else if !localRequest(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func localRequest(r *http.Request) bool {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if !isLoopbackHost(host) {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && isLoopbackHost(u.Hostname())
}

func serveHTTP(s *server.MCPServer, addr, token string) error {
	if err := checkHTTPConfig(addr, token); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", guard(token, server.NewStreamableHTTPServer(s)))
	fmt.Fprintf(os.Stderr, "circle-cli-mcp serving MCP over streamable HTTP at %s\n", addr)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}

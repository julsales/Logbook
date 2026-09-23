package loopback

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Server starts an httptest server bound to 127.0.0.1.
// Production Ollama URLs reject localhost, ::1, and wildcards, so tests that
// feed srv.URL into validateLocalHTTPPath must not use httptest's default
// listener (which is IPv6 on some Windows runners).
func Server(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen 127.0.0.1: %v", err)
	}
	srv := httptest.NewUnstartedServer(handler)
	_ = srv.Listener.Close()
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

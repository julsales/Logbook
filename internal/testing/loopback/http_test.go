package loopback

import (
	"net/http"
	"net/url"
	"testing"
)

func TestServerListensOn127001(t *testing.T) {
	srv := Server(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	parsed, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Hostname() != "127.0.0.1" {
		t.Fatalf("Server URL host = %q, want 127.0.0.1 (got %s)", parsed.Hostname(), srv.URL)
	}
	if parsed.Scheme != "http" {
		t.Fatalf("Server URL scheme = %q, want http", parsed.Scheme)
	}
}

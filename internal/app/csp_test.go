package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssetCSPMiddlewareSetsRestrictivePolicy(t *testing.T) {
	innerCalled := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		innerCalled = true
		w.WriteHeader(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/index.html", nil)
	AssetCSPMiddleware(inner).ServeHTTP(rec, req)

	if !innerCalled {
		t.Fatal("middleware did not invoke the next handler")
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if csp == "" {
		t.Fatal("Content-Security-Policy header is empty")
	}
	if strings.Contains(csp, "default-src *") {
		t.Fatalf("CSP allows default-src *: %s", csp)
	}
	if strings.Contains(csp, "connect-src *") {
		t.Fatalf("CSP allows connect-src *: %s", csp)
	}
	for _, want := range []string{
		"script-src 'self' 'unsafe-eval'",
		"script-src-attr 'none'",
		"style-src 'self' 'unsafe-inline'",
		"frame-src 'none'",
		"frame-ancestors 'none'",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'none'",
		"worker-src 'none'",
		"child-src 'none'",
	} {
		if !strings.Contains(csp, want) {
			t.Fatalf("CSP %q missing %q", csp, want)
		}
	}
}

package app

import "net/http"

// AssetContentSecurityPolicy is the CSP applied to Wails asset-server responses.
// Wails IPC needs script-src 'unsafe-eval'; styles use inline token classes.
const AssetContentSecurityPolicy = "default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'self'"

// AssetCSPMiddleware sets a restrictive Content-Security-Policy on every asset response.
func AssetCSPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", AssetContentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

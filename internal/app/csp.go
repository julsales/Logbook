package app

import "net/http"

// AssetContentSecurityPolicy is the CSP applied to Wails asset-server responses.
// Wails IPC still requires script-src 'unsafe-eval'; Tailwind/token classes use
// style-src 'unsafe-inline'. The remaining directives close frames, workers,
// forms, and inline event-handler attributes.
const AssetContentSecurityPolicy = "default-src 'self'; script-src 'self' 'unsafe-eval'; script-src-attr 'none'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; frame-src 'none'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; form-action 'none'; worker-src 'none'; child-src 'none'"

// AssetCSPMiddleware sets a restrictive Content-Security-Policy on every asset response.
func AssetCSPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", AssetContentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

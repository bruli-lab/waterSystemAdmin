package web

import (
	"net/http"
	"strings"
)

// contentSecurityPolicy restricts where resources may load from. Scripts and
// styles keep 'unsafe-inline' because the templates use inline <script> blocks,
// inline onclick handlers and style attributes; everything served from the app
// is same-origin, and the only third parties are the jsDelivr CDN (Bootstrap and
// its icons) and Google Fonts. frame-ancestors, object-src and base-uri are
// locked down to blunt clickjacking and base-tag injection.
var contentSecurityPolicy = strings.Join([]string{
	"default-src 'self'",
	"base-uri 'none'",
	"object-src 'none'",
	"frame-ancestors 'none'",
	"form-action 'self'",
	"img-src 'self'",
	"connect-src 'self'",
	"script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net",
	"style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net https://fonts.googleapis.com",
	"font-src 'self' https://fonts.gstatic.com https://cdn.jsdelivr.net",
}, "; ")

var securityHeaders = map[string]string{
	"Content-Security-Policy":   contentSecurityPolicy,
	"X-Frame-Options":           "DENY",
	"X-Content-Type-Options":    "nosniff",
	"Referrer-Policy":           "no-referrer",
	"Permissions-Policy":        "camera=(), microphone=(), geolocation=()",
	"Strict-Transport-Security": "max-age=31536000",
}

// SecurityHeaders sets a fixed set of security response headers on every
// response. It is the outermost middleware so the headers are present on error
// responses too.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		for name, value := range securityHeaders {
			h.Set(name, value)
		}
		next.ServeHTTP(w, r)
	})
}

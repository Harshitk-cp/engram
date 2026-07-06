package middleware

import "net/http"

// contentSecurityPolicy is scoped to the console SPA plus the Razorpay Checkout
// modal. script-src stays strict (no 'unsafe-inline'/'unsafe-eval') because the
// built console loads only external bundles from 'self'; the Razorpay checkout.js
// and its modal iframe are allowed via *.razorpay.com. frame-ancestors 'none'
// blocks clickjacking. Nested bank 3-D-Secure frames live inside Razorpay's own
// iframe and are governed by Razorpay's CSP, not ours, so *.razorpay.com suffices.
const contentSecurityPolicy = "default-src 'self'; " +
	"base-uri 'self'; " +
	"object-src 'none'; " +
	"frame-ancestors 'none'; " +
	"script-src 'self' https://*.razorpay.com; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: https:; " +
	"font-src 'self' data:; " +
	"connect-src 'self' https://*.razorpay.com; " +
	"frame-src https://*.razorpay.com; " +
	"form-action 'self'"

// SecurityHeaders sets a baseline of hardening headers on every response:
// clickjacking protection (X-Frame-Options + CSP frame-ancestors), MIME-sniffing
// protection, referrer trimming, and the Content-Security-Policy above. HSTS is
// intentionally left to the TLS-terminating proxy (Caddy) in production.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

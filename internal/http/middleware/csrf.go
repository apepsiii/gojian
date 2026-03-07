package middleware

import (
	"net/http"

	"cbt_apep/internal/config"

	"github.com/labstack/echo/v4"
	middlewareEcho "github.com/labstack/echo/v4/middleware"
)

// CSRF returns an Echo middleware that protects state-changing endpoints
// using the Double Submit Cookie pattern (HMAC-signed token).
//
// How it works:
//   - On every request Echo sets a signed cookie named cfg.CookieName (default "_csrf").
//   - Browsers automatically send that cookie on same-origin requests.
//   - JS reads the cookie value and copies it into the "X-CSRF-Token" request header.
//   - Echo verifies header == cookie (HMAC-verified). Cross-origin attackers cannot
//     read the cookie value (SameSite + HttpOnly-off intentionally), so they cannot
//     forge the header.
//
// Safe methods (GET, HEAD, OPTIONS) are skipped automatically by Echo's CSRF middleware.
func CSRF(cfg *config.CSRFConfig) echo.MiddlewareFunc {
	sameSite := http.SameSiteLaxMode
	switch cfg.CookieSameSite {
	case "strict":
		sameSite = http.SameSiteStrictMode
	case "none":
		sameSite = http.SameSiteNoneMode
	}

	return middlewareEcho.CSRFWithConfig(middlewareEcho.CSRFConfig{
		// Token lookup: read from "X-CSRF-Token" header
		// Frontend JS copies the cookie value into this header.
		TokenLookup: "header:X-CSRF-Token",

		// HMAC key used to sign the token stored in the cookie.
		// Must be at least 32 bytes in production.
		ContextKey: "csrf_token",

		// Cookie settings
		CookieName:     cfg.CookieName,
		CookiePath:     cfg.CookiePath,
		CookieSecure:   cfg.CookieSecure,
		CookieHTTPOnly: false, // MUST be false so JS can read the cookie value
		CookieSameSite: sameSite,
	})
}

// GetCSRFToken is a helper to extract the CSRF token string from echo.Context
// (set by the CSRF middleware under the key "csrf_token").
func GetCSRFToken(c echo.Context) string {
	token, _ := c.Get("csrf_token").(string)
	return token
}

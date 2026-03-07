package middleware

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"cbt_apep/internal/config"
	"cbt_apep/internal/http/response"

	"github.com/labstack/echo/v4"
)

// loginEntry tracks attempts for a single IP within the sliding window.
type loginEntry struct {
	mu       sync.Mutex
	attempts []time.Time
}

// LoginRateLimit returns an Echo middleware that limits login attempts per IP
// using a sliding window counter. Default: 10 attempts per minute (configurable).
func LoginRateLimit(cfg *config.RateLimitConfig, log *slog.Logger) echo.MiddlewareFunc {
	// Fallback to safe defaults if config is zero-valued.
	maxAttempts := cfg.LoginMaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 10
	}
	window := cfg.LoginWindow
	if window <= 0 {
		window = time.Minute
	}

	type store struct {
		mu      sync.Mutex
		entries map[string]*loginEntry
	}
	s := &store{entries: make(map[string]*loginEntry)}

	// Prune stale entries periodically to prevent unbounded memory growth.
	go func() {
		ticker := time.NewTicker(window)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			s.mu.Lock()
			for ip, entry := range s.entries {
				entry.mu.Lock()
				valid := entry.attempts[:0]
				for _, t := range entry.attempts {
					if now.Sub(t) < window {
						valid = append(valid, t)
					}
				}
				entry.attempts = valid
				if len(valid) == 0 {
					delete(s.entries, ip)
				}
				entry.mu.Unlock()
			}
			s.mu.Unlock()
		}
	}()

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := c.RealIP()

			s.mu.Lock()
			e, ok := s.entries[ip]
			if !ok {
				e = &loginEntry{}
				s.entries[ip] = e
			}
			s.mu.Unlock()

			e.mu.Lock()
			now := time.Now()
			// Slide the window: drop attempts older than the window.
			valid := e.attempts[:0]
			for _, t := range e.attempts {
				if now.Sub(t) < window {
					valid = append(valid, t)
				}
			}
			e.attempts = valid

			if len(e.attempts) >= maxAttempts {
				e.mu.Unlock()
				if log != nil {
					log.Warn("login rate limit exceeded",
						"ip", ip,
						"attempts", len(valid),
						"window", window.String(),
					)
				}
				return response.Error(c, http.StatusTooManyRequests, "too many login attempts, please try again later", nil)
			}

			e.attempts = append(e.attempts, now)
			e.mu.Unlock()

			return next(c)
		}
	}
}

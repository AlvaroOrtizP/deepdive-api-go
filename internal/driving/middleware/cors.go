package middleware

import (
	"net/http"
	"regexp"
	"strings"

	"deepdive-api/internal/config"
)

const (
	corsMethods = "GET,POST,PUT,PATCH,DELETE"
	noCache     = "no-cache, no-store, max-age=0, must-revalidate"
)

// CORS reproduce la configuracion de SecurityConfig: origenes con patron,
// credenciales, cabeceras permitidas abiertas, Authorization expuesto y maxAge=0.
// Se aplica siempre, aunque SECURITY_ENABLED=false.
func CORS(cfg *config.Config) func(http.Handler) http.Handler {
	patterns := compileOriginPatterns(cfg.CORS.AllowedOrigins)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			if !originAllowed(patterns, origin) {
				w.Header().Set("Cache-Control", noCache)
				http.Error(w, "Invalid CORS request", http.StatusForbidden)
				return
			}

			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Expose-Headers", "Authorization")

			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", corsMethods)
				requested := r.Header.Get("Access-Control-Request-Headers")
				if requested == "" {
					requested = "*"
				}
				w.Header().Set("Access-Control-Allow-Headers", requested)
				w.Header().Set("Access-Control-Max-Age", "0")
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type originPattern struct {
	raw string
	re  *regexp.Regexp
}

func compileOriginPatterns(origins []string) []originPattern {
	patterns := make([]originPattern, 0, len(origins))
	for _, origin := range origins {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		patterns = append(patterns, originPattern{
			raw: origin,
			re:  regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(origin), `\*`, `.*`) + "$"),
		})
	}
	return patterns
}

func originAllowed(patterns []originPattern, origin string) bool {
	for _, pattern := range patterns {
		if pattern.raw == origin || pattern.re.MatchString(origin) {
			return true
		}
	}
	return false
}

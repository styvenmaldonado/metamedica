package middleware

import (
	"errors"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// getIP returns the real IP address of the client.
// It checks if the request comes from a trusted proxy. If so, it uses the X-Forwarded-For header.
// Otherwise, it uses the remote address of the request, ignoring the header to prevent spoofing.
func getIP(r *http.Request, trustedProxies []string) string {
	// Parse trusted proxies CIDRs
	var trustedCIDRs []*net.IPNet
	for _, proxy := range trustedProxies {
		_, cidr, err := net.ParseCIDR(proxy)
		if err != nil {
			// Try parsing as a single IP if CIDR parsing fails
			ip := net.ParseIP(proxy)
			if ip != nil {
				// Create a CIDR for a single IP
				_, cidr, _ = net.ParseCIDR(ip.String() + "/32")
			} else {
				log.Printf("Invalid trusted proxy format: %s", proxy)
				continue
			}
		}
		trustedCIDRs = append(trustedCIDRs, cidr)
	}

	// Get the remote IP
	remoteIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remoteIP = r.RemoteAddr
	}

	// Check if the remote IP is in the trusted list
	isTrusted := false
	parsedRemoteIP := net.ParseIP(remoteIP)
	for _, cidr := range trustedCIDRs {
		if cidr.Contains(parsedRemoteIP) {
			isTrusted = true
			break
		}
	}

	// If the proxy is trusted, use the X-Forwarded-For header
	if isTrusted {
		if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
			return strings.Split(forwardedFor, ",")[0]
		}
	}

	// Otherwise, use the remote address
	return remoteIP
}

func RateLimiterMiddleware(repo repository.RateLimiterRepository, limiterCfg *config.RateLimiterConfig, appCfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			ip := getIP(r, appCfg.TrustedProxies)

			key := "ratelimit:" + r.URL.Path + ":" + ip

			count, err := repo.Increment(r.Context(), key, limiterCfg.Window)
			if err != nil {
				log.Printf("Rate limiter error, blocking request: %v", err)
				apperror.RespondWithError(w, apperror.NewAppError(errors.New("Too Many Requests"), apperror.ErrCodeValidation))
				return
			}

			if count > limiterCfg.Limit {
				apperror.RespondWithError(w, apperror.NewAppError(errors.New("Too Many Requests"), apperror.ErrCodeValidation))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

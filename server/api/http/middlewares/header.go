// app/server/api/http/middlewares/helmet.go
package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/helmet"
)

func Helmet() fiber.Handler {
	return helmet.New(helmet.Config{
		// Basic browser protections
		XSSProtection:      "0", // Modern browsers ignore it, kept for legacy
		ContentTypeNosniff: "nosniff",
		XFrameOptions:      "DENY", // Stronger than SAMEORIGIN if you don’t use iframes

		// HTTPS security (enable when you’re fully HTTPS)
		HSTSMaxAge:            31536000, // 1 year
		HSTSExcludeSubdomains: false,
		HSTSPreloadEnabled:    false, // enable only when you submit domain to preload list

		// CSP (start simple, tighten later)
		ContentSecurityPolicy: "default-src 'self'",
		CSPReportOnly:         false,

		// Privacy & permissions
		ReferrerPolicy:   "no-referrer",
		PermissionPolicy: "geolocation=(), microphone=(), camera=()",

		// Cross-origin isolation
		CrossOriginEmbedderPolicy: "require-corp",
		CrossOriginOpenerPolicy:   "same-origin",
		CrossOriginResourcePolicy: "same-origin",

		// Extra hardening
		OriginAgentCluster:    "?1",
		XDNSPrefetchControl:   "off",
		XDownloadOptions:      "noopen",
		XPermittedCrossDomain: "none",
	})
}

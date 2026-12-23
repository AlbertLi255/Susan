package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/auth/platform"
	"github.com/ollama/ollama/envconfig"
)

// accountCORSWriter strips CORS headers for account routes before the
// response is flushed. gin-contrib/cors writes OPTIONS responses itself, so
// stripping after c.Next() is too late for preflight.
type accountCORSWriter struct {
	gin.ResponseWriter
	strip bool
}

func (w *accountCORSWriter) stripHeaders() {
	if w == nil || !w.strip {
		return
	}
	h := w.Header()
	h.Del("Access-Control-Allow-Origin")
	h.Del("Access-Control-Allow-Credentials")
	h.Del("Access-Control-Allow-Headers")
	h.Del("Access-Control-Allow-Methods")
	h.Del("Access-Control-Expose-Headers")
}

func (w *accountCORSWriter) WriteHeader(code int) {
	w.stripHeaders()
	w.ResponseWriter.WriteHeader(code)
}

func (w *accountCORSWriter) Write(b []byte) (int, error) {
	w.stripHeaders()
	return w.ResponseWriter.Write(b)
}

func (w *accountCORSWriter) WriteHeaderNow() {
	w.stripHeaders()
	w.ResponseWriter.WriteHeaderNow()
}

func accountCORSWrapMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isLocalAccountRoute(c.Request.URL.Path) {
			origin := strings.TrimSpace(c.GetHeader("Origin"))
			if origin != "" && !accountOriginAllowed(origin) {
				c.Writer = &accountCORSWriter{ResponseWriter: c.Writer, strip: true}
			}
		}
		c.Next()
	}
}

// localAccountRoutes are the daemon endpoints that expose account state or
// Device Flow. They require X-Susan-Daemon-Token and do not CORS-allow
// arbitrary localhost origins.
func isLocalAccountRoute(path string) bool {
	switch path {
	case "/api/me", "/api/signout", "/api/signin/device", "/api/balance", "/api/usage":
		return true
	}
	return strings.HasPrefix(path, "/api/user/keys/")
}

// accountLocalAuthMiddleware requires the local daemon token on account
// routes. Missing or wrong tokens return 401. CORS for these routes is
// restricted after the handler so a browser on an arbitrary localhost origin
// cannot read the response. Requests are not aborted solely because Origin is
// an ephemeral Desktop UI port: same-machine callers authenticate with the
// token, and the UI proxy injects it.
func accountLocalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isLocalAccountRoute(c.Request.URL.Path) {
			c.Next()
			return
		}

		if c.Request.Method != http.MethodOptions {
			if !platform.DaemonTokenMatches(c.GetHeader(platform.DaemonTokenHeader)) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				restrictAccountCORS(c)
				return
			}
		}

		c.Next()
		restrictAccountCORS(c)
	}
}

func restrictAccountCORS(c *gin.Context) {
	origin := strings.TrimSpace(c.GetHeader("Origin"))
	if origin == "" || accountOriginAllowed(origin) {
		return
	}
	h := c.Writer.Header()
	h.Del("Access-Control-Allow-Origin")
	h.Del("Access-Control-Allow-Credentials")
	h.Del("Access-Control-Allow-Headers")
	h.Del("Access-Control-Allow-Methods")
	h.Del("Access-Control-Expose-Headers")
}

// accountOriginAllowed permits only origins explicitly listed in
// SUSAN_ORIGINS. The default AllowedOrigins() localhost wildcards do not
// apply to the account routes.
func accountOriginAllowed(origin string) bool {
	explicit := strings.TrimSpace(envconfig.Var("SUSAN_ORIGINS"))
	if explicit == "" {
		return false
	}
	for _, allowed := range strings.Split(explicit, ",") {
		if strings.TrimSpace(allowed) == origin {
			return true
		}
	}
	return false
}

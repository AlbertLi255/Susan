//go:build windows || darwin

package ui

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/ollama/ollama/auth/platform"
)

//go:embed app/dist
var appFS embed.FS

// appHandler returns an HTTP handler that serves the React SPA.
// It tries to serve real files first, then falls back to index.html for React Router.
func (s *Server) appHandler() http.Handler {
	// Strip the dist prefix so URLs look clean
	fsys, _ := fs.Sub(appFS, "app/dist")
	fileServer := http.FileServer(http.FS(fsys))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p != "" && p != "index.html" {
			if _, err := fsys.Open(p); err == nil {
				// Serve the file directly
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		// Fallback – serve index.html for unknown paths so React Router works
		data, err := fs.ReadFile(fsys, "index.html")
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				http.NotFound(w, r)
			} else {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
		data = injectAllowedVerificationHosts(data, platform.AllowedVerificationHosts())
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(data))
	})
}

func injectAllowedVerificationHosts(html []byte, hosts []string) []byte {
	idx := bytes.Index(html, []byte("</head>"))
	if idx < 0 {
		return html
	}
	encoded, err := json.Marshal(hosts)
	if err != nil {
		return html
	}
	snippet := append([]byte("<script>window.__SUSAN_ALLOWED_VERIFICATION_HOSTS__ = "), encoded...)
	snippet = append(snippet, []byte(";</script>\n")...)
	out := make([]byte, 0, len(html)+len(snippet))
	out = append(out, html[:idx]...)
	out = append(out, snippet...)
	out = append(out, html[idx:]...)
	return out
}

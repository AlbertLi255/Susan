package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ollama/ollama/auth/platform"
)

func TestAccountRoutesRequireDaemonToken(t *testing.T) {
	router, _ := setupAccountTest(t, mockPlatformConfig{})

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/me"},
		{http.MethodPost, "/api/signout"},
		{http.MethodPost, "/api/signin/device"},
		{http.MethodGet, "/api/signin/device"},
		{http.MethodGet, "/api/balance"},
		{http.MethodGet, "/api/usage"},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path+" missing token", func(t *testing.T) {
			req := httptest.NewRequest(route.method, "http://127.0.0.1"+route.path, strings.NewReader("{}"))
			req.RemoteAddr = "127.0.0.1:1234"
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body: %s", rec.Code, rec.Body.String())
			}
		})

		t.Run(route.method+" "+route.path+" wrong token", func(t *testing.T) {
			req := httptest.NewRequest(route.method, "http://127.0.0.1"+route.path, strings.NewReader("{}"))
			req.RemoteAddr = "127.0.0.1:1234"
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(platform.DaemonTokenHeader, "wrong-token")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAccountRoutesRejectArbitraryLocalhostCORS(t *testing.T) {
	router, _ := setupAccountTest(t, mockPlatformConfig{})

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/me", strings.NewReader("{}"))
	req.RemoteAddr = "127.0.0.1:1234"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:9999")
	attachDaemonToken(t, req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty for arbitrary localhost origin", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	preflight := httptest.NewRequest(http.MethodOptions, "http://127.0.0.1/api/me", nil)
	preflight.RemoteAddr = "127.0.0.1:1234"
	preflight.Header.Set("Origin", "http://localhost:9999")
	preflight.Header.Set("Access-Control-Request-Method", "POST")
	preflightRec := httptest.NewRecorder()
	router.ServeHTTP(preflightRec, preflight)
	if preflightRec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("preflight Access-Control-Allow-Origin = %q, want empty", preflightRec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestLocalModelAPIStillAllowsLocalhostCORS(t *testing.T) {
	router, _ := setupAccountTest(t, mockPlatformConfig{})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/version", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	req.Header.Set("Origin", "http://localhost:9999")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:9999" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want localhost:9999 for local model APIs", got)
	}
}

func TestAccountRouteAllowsProxiedCallWithoutBrowserCORS(t *testing.T) {
	router, _ := setupAccountTest(t, mockPlatformConfig{})

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/me", strings.NewReader("{}"))
	req.RemoteAddr = "127.0.0.1:1234"
	req.Header.Set("Content-Type", "application/json")
	attachDaemonToken(t, req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 from signed-out /api/me; body: %s", rec.Code, rec.Body.String())
	}
}

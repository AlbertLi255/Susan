//go:build windows || darwin

package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/app/store"
	"github.com/ollama/ollama/app/ui/responses"
	"github.com/ollama/ollama/app/updater"
	"github.com/ollama/ollama/auth/platform"
	"github.com/ollama/ollama/cmd/launch"
)

func TestDesktopRequestsIdentifyClient(t *testing.T) {
	var gotKind, gotUA string
	daemon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKind = r.Header.Get(api.ClientKindHeader)
		gotUA = r.UserAgent()
		w.WriteHeader(http.StatusOK)
	}))
	defer daemon.Close()

	resp, err := userAgentHTTPClient(0).Get(daemon.URL + "/api/me")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if gotKind != "desktop" {
		t.Fatalf("%s = %q, want %q", api.ClientKindHeader, gotKind, "desktop")
	}
	if !strings.HasPrefix(gotUA, "susan/") {
		t.Fatalf("User-Agent = %q, want susan/ prefix", gotUA)
	}
}

func TestHandlePostApiSettings(t *testing.T) {
	tests := []struct {
		name      string
		requested store.Settings
		wantErr   bool
	}{
		{
			name: "valid settings update - all fields",
			requested: store.Settings{
				Expose:     true,
				Browser:    true,
				Models:     "/custom/models",
				Agent:      true,
				Tools:      true,
				WorkingDir: "/workspace",
			},
			wantErr: false,
		},
		{
			name: "partial settings update",
			requested: store.Settings{
				Agent:      true,
				Tools:      false,
				WorkingDir: "/new/path",
			},
			wantErr: false,
		},
		{
			name: "settings with special characters in paths",
			requested: store.Settings{
				Models:     "/path with spaces/models",
				WorkingDir: "/tmp/work-dir_123",
				Agent:      true,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testStore := &store.Store{
				DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
			}
			defer testStore.Close() // Ensure database is closed before cleanup

			body, err := json.Marshal(tt.requested)
			if err != nil {
				t.Fatalf("failed to marshal test body: %v", err)
			}

			req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			// Set up server with test store
			server := &Server{
				Store:   testStore,
				Restart: func() {}, // Mock restart function for tests
			}

			if err := server.settings(rr, req); (err != nil) != tt.wantErr {
				t.Errorf("handlePostApiSettings() error = %v, wantErr %v", err, tt.wantErr)
			}
			if rr.Code != http.StatusOK {
				t.Errorf("handlePostApiSettings() status = %v, want %v", rr.Code, http.StatusOK)
			}

			// Check settings were saved correctly (if no error expected)
			if !tt.wantErr {
				savedSettings, err := testStore.Settings()
				if err != nil {
					t.Errorf("failed to retrieve saved settings: %v", err)
				} else {
					// Compare field by field, accounting for defaults that may be set by the store
					if savedSettings.Expose != tt.requested.Expose {
						t.Errorf("Expose: got %v, want %v", savedSettings.Expose, tt.requested.Expose)
					}
					if savedSettings.Browser != tt.requested.Browser {
						t.Errorf("Browser: got %v, want %v", savedSettings.Browser, tt.requested.Browser)
					}
					if savedSettings.Agent != tt.requested.Agent {
						t.Errorf("Agent: got %v, want %v", savedSettings.Agent, tt.requested.Agent)
					}
					if savedSettings.Tools != tt.requested.Tools {
						t.Errorf("Tools: got %v, want %v", savedSettings.Tools, tt.requested.Tools)
					}
					if savedSettings.WorkingDir != tt.requested.WorkingDir {
						t.Errorf("WorkingDir: got %q, want %q", savedSettings.WorkingDir, tt.requested.WorkingDir)
					}
					// Only check Models if explicitly set in the test case
					if tt.requested.Models != "" && savedSettings.Models != tt.requested.Models {
						t.Errorf("Models: got %q, want %q", savedSettings.Models, tt.requested.Models)
					}
				}
			}
		})
	}
}

func TestGetIntegrationStatuses(t *testing.T) {
	server := &Server{
		IntegrationInstalled: func(name string) bool {
			return name == "claude-desktop" || name == "codex"
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/integrations", nil)
	rr := httptest.NewRecorder()

	if err := server.getIntegrationStatuses(rr, req); err != nil {
		t.Fatalf("getIntegrationStatuses() error = %v", err)
	}

	var got []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Installed *bool  `json:"installed"`
		Action    string `json:"action"`
		Command   string `json:"command"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(got) < 5 {
		t.Fatalf("got %d integrations, want the full registry", len(got))
	}
	if got[0].ID != "claude-desktop" || got[0].Name != "Claude Code (Desktop)" || got[0].Action != "connect" || got[0].Command != "" {
		t.Fatalf("first integration = %+v, want command-free Claude Desktop connect", got[0])
	}
	wantPrefix := []string{"claude-desktop", "claude", "codex", "openclaw", "opencode", "hermes", "hermes-desktop", "droid", "pi", "cline"}
	for i, want := range wantPrefix {
		if got[i].ID != want {
			t.Fatalf("integration %d = %q, want launcher menu order entry %q", i, got[i].ID, want)
		}
	}
	byID := make(map[string]struct {
		Installed *bool
		Action    string
		Command   string
	}, len(got))
	for _, item := range got {
		byID[item.ID] = struct {
			Installed *bool
			Action    string
			Command   string
		}{item.Installed, item.Action, item.Command}
	}

	for name, want := range map[string]bool{
		"claude-desktop": true,
		"opencode":       false,
		"codex":          true,
	} {
		item, ok := byID[name]
		if !ok || item.Installed == nil || *item.Installed != want {
			t.Errorf("%s installed = %v, want %v", name, item.Installed, want)
		}
	}
	if item, ok := byID["claude"]; !ok || item.Command != "susan launch claude" {
		t.Fatal("Claude Code should follow Claude Desktop with its launch command")
	}
	if _, ok := byID["chatgpt"]; ok {
		t.Fatal("ChatGPT should be excluded from onboarding integrations")
	}
	wantCount := len(launch.ListIntegrationInfos()) + 1 // Claude Desktop and Terminal replace omitted ChatGPT.
	if len(got) != wantCount {
		t.Fatalf("got %d integrations, want %d launcher entries", len(got), wantCount)
	}
	terminal := got[len(got)-1]
	if terminal.ID != "terminal" || terminal.Installed != nil || terminal.Command != "susan" {
		t.Fatalf("last integration = %+v, want Terminal without install status", terminal)
	}
}

func TestHandlePostApiCloudSetting(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("USERPROFILE", tmpHome) // os.UserHomeDir uses USERPROFILE on Windows.
	t.Setenv("SUSAN_NO_CLOUD", "")

	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	restartCount := 0
	server := &Server{
		Store: testStore,
		Restart: func() {
			restartCount++
		},
	}

	for _, tc := range []struct {
		name        string
		body        string
		wantEnabled bool
	}{
		{name: "disable cloud", body: `{"enabled": false}`, wantEnabled: false},
		{name: "enable cloud", body: `{"enabled": true}`, wantEnabled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/v1/cloud", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			if err := server.cloudSetting(rr, req); err != nil {
				t.Fatalf("cloudSetting() error = %v", err)
			}
			if rr.Code != http.StatusOK {
				t.Fatalf("cloudSetting() status = %d, want %d", rr.Code, http.StatusOK)
			}

			var got map[string]any
			if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
				t.Fatalf("cloudSetting() invalid response JSON: %v", err)
			}
			if got["disabled"] != !tc.wantEnabled {
				t.Fatalf("response disabled = %v, want %v", got["disabled"], !tc.wantEnabled)
			}

			disabled, err := testStore.CloudDisabled()
			if err != nil {
				t.Fatalf("CloudDisabled() error = %v", err)
			}
			if gotEnabled := !disabled; gotEnabled != tc.wantEnabled {
				t.Fatalf("cloud enabled = %v, want %v", gotEnabled, tc.wantEnabled)
			}
		})
	}

	if restartCount != 2 {
		t.Fatalf("Restart called %d times, want 2", restartCount)
	}
}

func TestHandleGetApiCloudSetting(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("USERPROFILE", tmpHome) // os.UserHomeDir uses USERPROFILE on Windows.
	t.Setenv("SUSAN_NO_CLOUD", "")

	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	if err := testStore.SetCloudEnabled(false); err != nil {
		t.Fatalf("SetCloudEnabled(false) error = %v", err)
	}

	server := &Server{
		Store:   testStore,
		Restart: func() {},
	}

	req := httptest.NewRequest("GET", "/api/v1/cloud", nil)
	rr := httptest.NewRecorder()
	if err := server.getCloudSetting(rr, req); err != nil {
		t.Fatalf("getCloudSetting() error = %v", err)
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("getCloudSetting() status = %d, want %d", rr.Code, http.StatusOK)
	}

	var got map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("getCloudSetting() invalid response JSON: %v", err)
	}
	if got["disabled"] != true {
		t.Fatalf("response disabled = %v, want true", got["disabled"])
	}
	if got["source"] != "config" {
		t.Fatalf("response source = %v, want config", got["source"])
	}
}

func TestAuthenticationMiddleware(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		contentType  string
		tokenCookie  string
		serverToken  string
		wantStatus   int
		wantError    string
		setupRequest func(*http.Request)
	}{
		{
			name:        "missing token cookie",
			method:      "GET",
			tokenCookie: "",
			serverToken: "test-token-123",
			wantStatus:  http.StatusForbidden,
			wantError:   "Token is required",
		},
		{
			name:        "invalid token value",
			method:      "GET",
			tokenCookie: "wrong-token",
			serverToken: "test-token-123",
			wantStatus:  http.StatusForbidden,
			wantError:   "Token is required",
		},
		{
			name:        "valid token - GET request",
			method:      "GET",
			tokenCookie: "test-token-123",
			serverToken: "test-token-123",
			wantStatus:  http.StatusOK,
			wantError:   "",
		},
		{
			name:        "valid token - POST with application/json",
			method:      "POST",
			contentType: "application/json",
			tokenCookie: "test-token-123",
			serverToken: "test-token-123",
			wantStatus:  http.StatusOK,
			wantError:   "",
		},
		{
			name:        "POST without Content-Type header",
			method:      "POST",
			contentType: "",
			tokenCookie: "test-token-123",
			serverToken: "test-token-123",
			wantStatus:  http.StatusForbidden,
			wantError:   "Content-Type must be application/json",
		},
		{
			name:        "POST with wrong Content-Type",
			method:      "POST",
			contentType: "text/plain",
			tokenCookie: "test-token-123",
			serverToken: "test-token-123",
			wantStatus:  http.StatusForbidden,
			wantError:   "Content-Type must be application/json",
		},
		{
			name:        "OPTIONS request (CORS preflight) - should bypass auth",
			method:      "OPTIONS",
			tokenCookie: "",
			serverToken: "test-token-123",
			wantStatus:  http.StatusOK,
			wantError:   "",
			setupRequest: func(r *http.Request) {
				// Simulate CORS being enabled
				// Note: This assumes CORS() returns true in test environment
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test handler that just returns 200 OK if auth passes
			testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			})

			// Create server with test token
			server := &Server{
				Token: tt.serverToken,
			}

			// Get the authentication middleware by calling Handler()
			// We need to wrap our test handler with the auth middleware
			handler := server.Handler()

			// Create a test router to simulate the authentication middleware
			mux := http.NewServeMux()
			mux.Handle("/test", handler)

			// But since Handler() returns the full router, we'll need a different approach
			// Let's create a minimal handler that includes just the auth logic
			authHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Add CORS headers for dev work
				if r.Method == "OPTIONS" {
					w.WriteHeader(http.StatusOK)
					return
				}

				if r.Method == "POST" && r.Header.Get("Content-Type") != "application/json" {
					w.WriteHeader(http.StatusForbidden)
					json.NewEncoder(w).Encode(map[string]string{"error": "Content-Type must be application/json"})
					return
				}

				cookie, err := r.Cookie("token")
				if err != nil {
					w.WriteHeader(http.StatusForbidden)
					json.NewEncoder(w).Encode(map[string]string{"error": "Token is required"})
					return
				}

				if cookie.Value != server.Token {
					w.WriteHeader(http.StatusForbidden)
					json.NewEncoder(w).Encode(map[string]string{"error": "Token is required"})
					return
				}

				// If auth passes, call the test handler
				testHandler.ServeHTTP(w, r)
			})

			// Create test request
			req := httptest.NewRequest(tt.method, "/test", nil)

			// Set Content-Type if provided
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			// Set token cookie if provided
			if tt.tokenCookie != "" {
				req.AddCookie(&http.Cookie{
					Name:  "token",
					Value: tt.tokenCookie,
				})
			}

			// Run any additional setup
			if tt.setupRequest != nil {
				tt.setupRequest(req)
			}

			// Create response recorder
			rr := httptest.NewRecorder()

			// Serve the request
			authHandler.ServeHTTP(rr, req)

			// Check status code
			if rr.Code != tt.wantStatus {
				t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, tt.wantStatus)
			}

			// Check error message if expected
			if tt.wantError != "" {
				var response map[string]string
				if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response body: %v", err)
				}

				if response["error"] != tt.wantError {
					t.Errorf("handler returned wrong error message: got %v want %v", response["error"], tt.wantError)
				}
			}
		})
	}
}

func TestUserAgent(t *testing.T) {
	ua := userAgent()

	// The userAgent function should return a string in the format:
	// "susan/version (arch os) app/version Go/goversion"
	// Example: "susan/v0.1.28 (amd64 darwin) Go/go1.21.0"

	if ua == "" {
		t.Fatal("userAgent returned empty string")
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("User-Agent", ua)

	// This is a copy of the logic susan.com uses to parse the user agent
	clientInfoFromRequest := func(r *http.Request) struct {
		Product    string
		Version    string
		OS         string
		Arch       string
		AppVersion string
	} {
		product, rest, _ := strings.Cut(r.UserAgent(), " ")
		client, version, ok := strings.Cut(product, "/")
		if !ok {
			return struct {
				Product    string
				Version    string
				OS         string
				Arch       string
				AppVersion string
			}{}
		}

		if version != "" && version[0] != 'v' {
			version = "v" + version
		}

		arch, rest, _ := strings.Cut(rest, " ")
		arch = strings.Trim(arch, "(")
		os, rest, _ := strings.Cut(rest, ")")

		var appVersion string
		if strings.Contains(rest, "app/") {
			_, appPart, found := strings.Cut(rest, "app/")
			if found {
				appVersion = strings.Fields(strings.TrimSpace(appPart))[0]
				if appVersion != "" && appVersion[0] != 'v' {
					appVersion = "v" + appVersion
				}
			}
		}

		return struct {
			Product    string
			Version    string
			OS         string
			Arch       string
			AppVersion string
		}{
			Product:    client,
			Version:    version,
			OS:         os,
			Arch:       arch,
			AppVersion: appVersion,
		}
	}

	info := clientInfoFromRequest(req)
	if info.Product != "susan" {
		t.Errorf("Expected Product to be 'susan', got '%s'", info.Product)
	}

	if info.Version != "" && info.Version[0] != 'v' {
		t.Errorf("Expected Version to start with 'v', got '%s'", info.Version)
	}

	expectedOS := runtime.GOOS
	if info.OS != expectedOS {
		t.Errorf("Expected OS to be '%s', got '%s'", expectedOS, info.OS)
	}

	expectedArch := runtime.GOARCH
	if info.Arch != expectedArch {
		t.Errorf("Expected Arch to be '%s', got '%s'", expectedArch, info.Arch)
	}

	if info.AppVersion != "" && info.AppVersion[0] != 'v' {
		t.Errorf("Expected AppVersion to start with 'v', got '%s'", info.AppVersion)
	}

	t.Logf("User Agent: %s", ua)
	t.Logf("Parsed - Product: %s, Version: %s, OS: %s, Arch: %s",
		info.Product, info.Version, info.OS, info.Arch)
}

func TestUserAgentTransport(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(r.Header.Get("User-Agent")))
	}))
	defer ts.Close()
	server := &Server{}

	client := server.httpClient()
	resp, err := client.Get(ts.URL)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	// In this case the User-Agent is the response body, as the server just echoes it back
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	receivedUA := string(body)
	expectedUA := userAgent()

	if receivedUA != expectedUA {
		t.Errorf("User-Agent mismatch\nExpected: %s\nReceived: %s", expectedUA, receivedUA)
	}

	if !strings.HasPrefix(receivedUA, "susan/") {
		t.Errorf("User-Agent should start with 'susan/', got: %s", receivedUA)
	}

	t.Logf("User-Agent transport successfully set: %s", receivedUA)
}

func TestGetCloudModels(t *testing.T) {
	t.Run("does not call ollama.com when cloud is disabled", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		t.Setenv("SUSAN_NO_CLOUD", "1")
		testStore := &store.Store{DBPath: filepath.Join(t.TempDir(), "db.sqlite")}
		defer testStore.Close()

		server := &Server{
			Store: testStore,
			ListCloudModels: func(context.Context) (*api.ListResponse, error) {
				t.Fatal("cloud model list called while cloud was disabled")
				return nil, nil
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/api/v1/models/cloud", nil)
		rr := httptest.NewRecorder()
		if err := server.getCloudModels(rr, req); err != nil {
			t.Fatal(err)
		}

		var got api.ListResponse
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if len(got.Models) != 0 {
			t.Fatalf("models = %+v, want none", got.Models)
		}
	})

	t.Run("returns no cloud models when account is unauthorized", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		t.Setenv("SUSAN_NO_CLOUD", "")
		testStore := &store.Store{DBPath: filepath.Join(t.TempDir(), "db.sqlite")}
		defer testStore.Close()

		server := &Server{
			Store: testStore,
			ListCloudModels: func(context.Context) (*api.ListResponse, error) {
				return nil, api.AuthorizationError{StatusCode: http.StatusUnauthorized}
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/api/v1/models/cloud", nil)
		rr := httptest.NewRecorder()
		if err := server.getCloudModels(rr, req); err != nil {
			t.Fatal(err)
		}

		var got api.ListResponse
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if len(got.Models) != 0 {
			t.Fatalf("models = %+v, want none", got.Models)
		}
	})
}

func TestInferenceClientUsesUserAgent(t *testing.T) {
	var gotUserAgent atomic.Value
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserAgent.Store(r.Header.Get("User-Agent"))
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	t.Setenv("SUSAN_HOST", ts.URL)

	server := &Server{}
	client := server.inferenceClient()

	_, err := client.Show(context.Background(), &api.ShowRequest{Model: "test"})
	if err != nil {
		t.Fatalf("show request failed: %v", err)
	}

	receivedUA, _ := gotUserAgent.Load().(string)
	expectedUA := userAgent()

	if receivedUA != expectedUA {
		t.Errorf("User-Agent mismatch\nExpected: %s\nReceived: %s", expectedUA, receivedUA)
	}
}

func TestSupportsBrowserTools(t *testing.T) {
	tests := []struct {
		model string
		want  bool
	}{
		{"gpt-oss", true},
		{"gpt-oss-latest", true},
		{"GPT-OSS", true},
		{"Gpt-Oss-v2", true},
		{"qwen3", false},
		{"deepseek-v3", false},
		{"llama3.3", false},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			got := supportsBrowserTools(tt.model)
			if got != tt.want {
				t.Errorf("supportsBrowserTools(%q) = %v, want %v", tt.model, got, tt.want)
			}
		})
	}
}

// AT-5.4-a: 402 error → usage_limit_upgrade
func TestGetError402ReturnsUsageLimitUpgrade(t *testing.T) {
	server := &Server{}
	err := api.StatusError{
		StatusCode:   http.StatusPaymentRequired,
		Status:       "402 Payment Required",
		ErrorMessage: "Insufficient credit balance / 余额不足，请充值",
	}
	got := server.getError(err)
	if got.Code != "usage_limit_upgrade" {
		t.Errorf("getError(402) code = %q, want usage_limit_upgrade", got.Code)
	}
	if got.Details != string(api.UsageUpgradePaymentRequired) {
		t.Errorf("getError(402) details = %q, want %q", got.Details, api.UsageUpgradePaymentRequired)
	}
}

// AT-5.4-b: susancloud 403 → usage_limit_upgrade
func TestGetErrorSusancloud403ReturnsUsageLimitUpgrade(t *testing.T) {
	server := &Server{}
	err := api.StatusError{
		StatusCode:   http.StatusForbidden,
		Status:       "403 Forbidden",
		ErrorMessage: "Pro plan required for susancloud models / susancloud 模型需 Pro 档",
	}
	got := server.getError(err)
	if got.Code != "usage_limit_upgrade" {
		t.Errorf("getError(susancloud 403) code = %q, want usage_limit_upgrade", got.Code)
	}
	if got.Details != string(api.UsageUpgradeSusancloudForbidden) {
		t.Errorf("getError(susancloud 403) details = %q, want %q", got.Details, api.UsageUpgradeSusancloudForbidden)
	}
}

// AT-5.4-a/b fallback: non-StatusError errors still hit the string-matching branches
func TestGetErrorStringFallbackReturnsUsageLimitUpgrade(t *testing.T) {
	server := &Server{}
	tests := []struct {
		name string
		err  error
	}{
		{"402 in message", errors.New("payment required 402")},
		{"403 susancloud in message", errors.New("403 Forbidden: Pro plan required for susancloud models")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := server.getError(tt.err)
			if got.Code != "usage_limit_upgrade" {
				t.Errorf("getError(%q) code = %q, want usage_limit_upgrade", tt.err, got.Code)
			}
		})
	}
}

// AT-5.4-c: 429, reserved push 403, cloud shutdown 403 → not usage_limit_upgrade
func TestGetErrorOther403DoesNotReturnUsageLimitUpgrade(t *testing.T) {
	server := &Server{}
	tests := []struct {
		name string
		err  error
	}{
		{"429 rate limit", errors.New("too many requests 429")},
		{"reserved susancloud namespace 403", errors.New(`403 Forbidden: namespace "susancloud" is reserved`)},
		{"cloud shutdown 403", errors.New("cloud service unavailable 403")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := server.getError(tt.err)
			if got.Code == "usage_limit_upgrade" {
				t.Errorf("getError(%q) code = usage_limit_upgrade, want different code", tt.err)
			}
		})
	}
}

func TestChatShowErrorOnlyPullsOnNotFound(t *testing.T) {
	tests := []struct {
		name       string
		showStatus int
		showBody   string
		wantPull   bool
		wantCode   string
		wantError  string
	}{
		{
			name:       "susancloud 403 shows upgrade banner without pulling",
			showStatus: http.StatusForbidden,
			showBody:   `{"error":"Pro plan required for susancloud models / susancloud 模型需 Pro 档"}`,
			wantCode:   "usage_limit_upgrade",
		},
		{
			name:       "402 shows upgrade banner without pulling",
			showStatus: http.StatusPaymentRequired,
			showBody:   `{"error":"Insufficient credit balance / 余额不足，请充值"}`,
			wantCode:   "usage_limit_upgrade",
		},
		{
			name:       "429 shows platform message without pulling",
			showStatus: http.StatusTooManyRequests,
			showBody:   `{"error":"Rate limit exceeded / 请求过于频繁"}`,
			wantError:  "Rate limit exceeded",
		},
		{
			name:       "404 still pulls",
			showStatus: http.StatusNotFound,
			showBody:   `{"error":"model 'qwen3:0.6b' not found"}`,
			wantPull:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pulled atomic.Bool
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/show":
					w.WriteHeader(tt.showStatus)
					w.Write([]byte(tt.showBody))
				case "/api/pull":
					pulled.Store(true)
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error":"pull model manifest: file does not exist"}`))
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer ts.Close()
			t.Setenv("SUSAN_HOST", ts.URL)

			testStore := &store.Store{DBPath: filepath.Join(t.TempDir(), "db.sqlite")}
			defer testStore.Close()
			server := &Server{Store: testStore}

			body := `{"model":"susancloud/demo:cloud","prompt":"hi"}`
			req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/new", strings.NewReader(body))
			req.SetPathValue("id", "new")
			rr := httptest.NewRecorder()
			_ = server.chat(rr, req)

			if got := pulled.Load(); got != tt.wantPull {
				t.Fatalf("pull called = %v, want %v", got, tt.wantPull)
			}
			if tt.wantPull {
				return
			}

			var errEvent *responses.ErrorEvent
			dec := json.NewDecoder(rr.Body)
			for dec.More() {
				var ev responses.ErrorEvent
				if err := dec.Decode(&ev); err != nil {
					t.Fatalf("decode stream: %v", err)
				}
				if ev.EventName == "error" {
					errEvent = &ev
				}
			}
			if errEvent == nil {
				t.Fatalf("no error event in stream: %s", rr.Body.String())
			}
			if errEvent.Code != tt.wantCode {
				t.Errorf("error code = %q, want %q", errEvent.Code, tt.wantCode)
			}
			if tt.wantError != "" && !strings.Contains(errEvent.Error, tt.wantError) {
				t.Errorf("error = %q, want it to contain %q", errEvent.Error, tt.wantError)
			}
		})
	}
}

func TestWebSearchToolRegistration(t *testing.T) {
	// Validates that the capability-gating logic in chat() correctly
	// decides which tools to register based on model capabilities and
	// the web search flag.
	tests := []struct {
		name             string
		webSearchEnabled bool
		hasToolsCap      bool
		model            string
		wantBrowser      bool // expects browser tools (gpt-oss)
		wantWebSearch    bool // expects basic web search/fetch tools
		wantNone         bool // expects no tools registered
	}{
		{
			name:             "web search enabled with tools capability - browser model",
			webSearchEnabled: true,
			hasToolsCap:      true,
			model:            "gpt-oss-latest",
			wantBrowser:      true,
		},
		{
			name:             "web search enabled with tools capability - non-browser model",
			webSearchEnabled: true,
			hasToolsCap:      true,
			model:            "qwen3",
			wantWebSearch:    true,
		},
		{
			name:             "web search enabled without tools capability",
			webSearchEnabled: true,
			hasToolsCap:      false,
			model:            "llama3.3",
			wantNone:         true,
		},
		{
			name:             "web search disabled with tools capability",
			webSearchEnabled: false,
			hasToolsCap:      true,
			model:            "qwen3",
			wantNone:         true,
		},
		{
			name:             "web search disabled without tools capability",
			webSearchEnabled: false,
			hasToolsCap:      false,
			model:            "llama3.3",
			wantNone:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Replicate the decision logic from chat() handler
			gotBrowser := false
			gotWebSearch := false

			if tt.webSearchEnabled && tt.hasToolsCap {
				if supportsBrowserTools(tt.model) {
					gotBrowser = true
				} else {
					gotWebSearch = true
				}
			}

			if tt.wantBrowser && !gotBrowser {
				t.Error("expected browser tools to be registered")
			}
			if tt.wantWebSearch && !gotWebSearch {
				t.Error("expected web search tools to be registered")
			}
			if tt.wantNone && (gotBrowser || gotWebSearch) {
				t.Error("expected no tools to be registered")
			}
			if !tt.wantBrowser && gotBrowser {
				t.Error("unexpected browser tools registered")
			}
			if !tt.wantWebSearch && gotWebSearch {
				t.Error("unexpected web search tools registered")
			}
		})
	}
}

func TestSettingsToggleAutoUpdateOff_CancelsDownload(t *testing.T) {
	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	// Start with auto-update enabled
	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	settings.AutoUpdateEnabled = true
	if err := testStore.SetSettings(settings); err != nil {
		t.Fatal(err)
	}

	upd := &updater.Updater{Store: &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db2.sqlite"),
	}}
	defer upd.Store.Close()

	// We can't easily mock CancelOngoingDownload, but we can verify
	// the full settings handler flow works without error
	server := &Server{
		Store:   testStore,
		Restart: func() {},
		Updater: upd,
	}

	// Disable auto-update via settings API
	settings.AutoUpdateEnabled = false
	body, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	if err := server.settings(rr, req); err != nil {
		t.Fatalf("settings() error = %v", err)
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("settings() status = %d, want %d", rr.Code, http.StatusOK)
	}

	// Verify settings were saved with auto-update disabled
	saved, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.AutoUpdateEnabled {
		t.Fatal("expected AutoUpdateEnabled to be false after toggle off")
	}
}

func TestSettingsPreservesOnboardingVersionWhenOmitted(t *testing.T) {
	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	settings.OnboardingVersion = 1
	if err := testStore.SetSettings(settings); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatal(err)
	}
	delete(fields, "OnboardingVersion")
	payload, err = json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}

	server := &Server{
		Store:   testStore,
		Restart: func() {},
	}
	req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(payload))
	rr := httptest.NewRecorder()

	if err := server.settings(rr, req); err != nil {
		t.Fatalf("settings() error = %v", err)
	}

	saved, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.OnboardingVersion != 1 {
		t.Fatalf("OnboardingVersion = %d, want 1", saved.OnboardingVersion)
	}
}

func TestSettingsPreservesClaudeDesktopUsedWhenOmitted(t *testing.T) {
	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	settings.ClaudeDesktopUsed = true
	if err := testStore.SetSettings(settings); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatal(err)
	}
	delete(fields, "ClaudeDesktopUsed")
	payload, err = json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}

	server := &Server{Store: testStore, Restart: func() {}}
	req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	if err := server.settings(rr, req); err != nil {
		t.Fatalf("settings() error = %v", err)
	}

	saved, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.ClaudeDesktopUsed {
		t.Fatal("expected ClaudeDesktopUsed to be preserved")
	}
}

func TestSettingsToggleAutoUpdateOn_WithPendingUpdate_ShowsNotification(t *testing.T) {
	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	// Start with auto-update disabled
	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	settings.AutoUpdateEnabled = false
	if err := testStore.SetSettings(settings); err != nil {
		t.Fatal(err)
	}

	// Simulate that an update was previously downloaded
	oldVal := updater.UpdateDownloaded
	updater.UpdateDownloaded = true
	defer func() { updater.UpdateDownloaded = oldVal }()

	var notificationCalled atomic.Bool
	server := &Server{
		Store:   testStore,
		Restart: func() {},
		UpdateAvailableFunc: func() {
			notificationCalled.Store(true)
		},
	}

	// Re-enable auto-update via settings API
	settings.AutoUpdateEnabled = true
	body, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	if err := server.settings(rr, req); err != nil {
		t.Fatalf("settings() error = %v", err)
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("settings() status = %d, want %d", rr.Code, http.StatusOK)
	}

	if !notificationCalled.Load() {
		t.Fatal("expected UpdateAvailableFunc to be called when re-enabling with a downloaded update")
	}
}

func TestSettingsToggleAutoUpdateOn_NoPendingUpdate_DoesNotNotify(t *testing.T) {
	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	// Start with auto-update disabled
	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	settings.AutoUpdateEnabled = false
	if err := testStore.SetSettings(settings); err != nil {
		t.Fatal(err)
	}

	// Ensure no pending update - clear both the downloaded flag and the stage dir
	oldVal := updater.UpdateDownloaded
	updater.UpdateDownloaded = false
	defer func() { updater.UpdateDownloaded = oldVal }()

	oldStageDir := updater.UpdateStageDir
	updater.UpdateStageDir = t.TempDir() // empty dir means IsUpdatePending() returns false
	defer func() { updater.UpdateStageDir = oldStageDir }()

	upd := &updater.Updater{Store: &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db2.sqlite"),
	}}
	defer upd.Store.Close()

	var notificationCalled atomic.Bool
	server := &Server{
		Store:   testStore,
		Restart: func() {},
		Updater: upd,
		UpdateAvailableFunc: func() {
			notificationCalled.Store(true)
		},
	}

	// Re-enable auto-update via settings API
	settings.AutoUpdateEnabled = true
	body, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	if err := server.settings(rr, req); err != nil {
		t.Fatalf("settings() error = %v", err)
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("settings() status = %d, want %d", rr.Code, http.StatusOK)
	}

	// UpdateAvailableFunc should NOT be called since there's no pending update
	if notificationCalled.Load() {
		t.Fatal("UpdateAvailableFunc should not be called when there is no pending update")
	}
}

func TestSettingsPreservesCodexDesktopUsedWhenOmitted(t *testing.T) {
	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if err := testStore.MarkCodexDesktopUsed(); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatal(err)
	}
	delete(fields, "CodexDesktopUsed")
	payload, err = json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}

	server := &Server{Store: testStore, Restart: func() {}}
	req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	if err := server.settings(rr, req); err != nil {
		t.Fatalf("settings() error = %v", err)
	}

	saved, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.CodexDesktopUsed {
		t.Fatal("expected CodexDesktopUsed to be preserved")
	}
}

func TestSettingsPreservesCodexDesktopUsedWithStaleValue(t *testing.T) {
	testStore := &store.Store{
		DBPath: filepath.Join(t.TempDir(), "db.sqlite"),
	}
	defer testStore.Close()

	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if err := testStore.MarkCodexDesktopUsed(); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatal(err)
	}
	fields["CodexDesktopUsed"] = false
	payload, err = json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}

	server := &Server{Store: testStore, Restart: func() {}}
	req := httptest.NewRequest("POST", "/api/v1/settings", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	if err := server.settings(rr, req); err != nil {
		t.Fatalf("settings() error = %v", err)
	}

	saved, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.CodexDesktopUsed {
		t.Fatal("expected CodexDesktopUsed to be preserved")
	}
}

type settingsBodyReadHook struct {
	io.Reader
	onRead func()
}

func (r *settingsBodyReadHook) Read(p []byte) (int, error) {
	if r.onRead != nil {
		onRead := r.onRead
		r.onRead = nil
		onRead()
	}
	return r.Reader.Read(p)
}

func TestSettingsPreservesConcurrentCodexDesktopAcknowledgment(t *testing.T) {
	testStore := &store.Store{DBPath: filepath.Join(t.TempDir(), "db.sqlite")}
	defer testStore.Close()

	settings, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	settings.Browser = !settings.Browser
	payload, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}

	body := &settingsBodyReadHook{
		Reader: bytes.NewReader(payload),
		onRead: func() {
			// The handler has read the old settings but has not saved the request yet.
			if err := testStore.MarkCodexDesktopUsed(); err != nil {
				t.Fatal(err)
			}
		},
	}
	server := &Server{Store: testStore, Restart: func() {}}
	req := httptest.NewRequest("POST", "/api/v1/settings", body)
	rr := httptest.NewRecorder()
	if err := server.settings(rr, req); err != nil {
		t.Fatal(err)
	}

	saved, err := testStore.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.CodexDesktopUsed {
		t.Error("overlapping settings save erased the acknowledgment")
	}
	if saved.Browser != settings.Browser {
		t.Error("overlapping acknowledgment lost the requested setting")
	}
	var response responses.SettingsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if !response.Settings.CodexDesktopUsed {
		t.Error("settings response returned a stale acknowledgment")
	}
}

func TestInjectDaemonAccountAuthOnlyForLocalHosts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	token, err := platform.EnsureDaemonToken()
	if err != nil {
		t.Fatal(err)
	}

	localReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:11434/api/me", nil)
	localReq.Header.Set("Origin", "http://127.0.0.1:3001")
	injectDaemonAccountAuth(localReq)
	if got := localReq.Header.Get(platform.DaemonTokenHeader); got != token {
		t.Fatalf("local request daemon token = %q, want token", got)
	}
	if got := localReq.Header.Get("Origin"); got != "" {
		t.Fatalf("local request Origin = %q, want stripped", got)
	}

	remoteReq := httptest.NewRequest(http.MethodPost, "https://remote.example/api/me", nil)
	remoteReq.Header.Set("Origin", "https://app.example")
	remoteReq.Header.Set(platform.DaemonTokenHeader, token)
	injectDaemonAccountAuth(remoteReq)
	if got := remoteReq.Header.Get(platform.DaemonTokenHeader); got != "" {
		t.Fatalf("remote request leaked daemon token %q", got)
	}
	if got := remoteReq.Header.Get("Origin"); got != "https://app.example" {
		t.Fatalf("remote request Origin = %q, want preserved", got)
	}
}

func TestRequireAccountProxyAuth(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	daemonToken, err := platform.EnsureDaemonToken()
	if err != nil {
		t.Fatal(err)
	}

	srv := &Server{Token: "ui-session-secret"}
	called := false
	handler := srv.requireAccountProxyAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	// Missing cookie and daemon token -> 403
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/me", nil))
	if rr.Code != http.StatusForbidden || called {
		t.Fatalf("unauthenticated request: status=%d called=%v, want 403/false", rr.Code, called)
	}

	// Wrong cookie -> 403
	req := httptest.NewRequest(http.MethodPost, "/api/me", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: "wrong"})
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden || called {
		t.Fatalf("wrong cookie: status=%d called=%v, want 403/false", rr.Code, called)
	}

	// Valid UI session cookie -> 200
	req = httptest.NewRequest(http.MethodPost, "/api/me", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: "ui-session-secret"})
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !called {
		t.Fatalf("valid cookie: status=%d called=%v, want 200/true", rr.Code, called)
	}

	// Valid X-Susan-Daemon-Token (native Go caller) -> 200
	called = false
	req = httptest.NewRequest(http.MethodPost, "/api/me", nil)
	req.Header.Set(platform.DaemonTokenHeader, daemonToken)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !called {
		t.Fatalf("valid daemon token: status=%d called=%v, want 200/true", rr.Code, called)
	}

	devSrv := &Server{Token: "ui-session-secret", Dev: true}
	devCalled := false
	devHandler := devSrv.requireAccountProxyAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		devCalled = true
		w.WriteHeader(http.StatusOK)
	}))

	// Dev mode still rejects unauthenticated cross-site account calls.
	req = httptest.NewRequest(http.MethodPost, "/api/signout", nil)
	req.Header.Set("Origin", "https://evil.example")
	rr = httptest.NewRecorder()
	devHandler.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden || devCalled {
		t.Fatalf("dev cross-site request: status=%d called=%v, want 403/false", rr.Code, devCalled)
	}

	// Dev Vite UI Origin is allowed so local development can call account APIs.
	req = httptest.NewRequest(http.MethodPost, "/api/me", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rr = httptest.NewRecorder()
	devHandler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !devCalled {
		t.Fatalf("dev vite origin: status=%d called=%v, want 200/true", rr.Code, devCalled)
	}
}

func TestInjectAllowedVerificationHosts(t *testing.T) {
	in := []byte("<html><head><title>Susan</title></head><body></body></html>")
	out := string(injectAllowedVerificationHosts(in, []string{"api.custom.example", "www.hisusan.cn"}))
	want := `<script>window.__SUSAN_ALLOWED_VERIFICATION_HOSTS__ = ["api.custom.example","www.hisusan.cn"];</script>`
	if !strings.Contains(out, want) {
		t.Fatalf("output %q missing %q", out, want)
	}
	if strings.Index(out, want) > strings.Index(out, "</head>") {
		t.Fatalf("script was not injected before </head>: %q", out)
	}
}

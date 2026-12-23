package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/ollama/ollama/auth/platform"
)

func TestClientSendsDaemonTokenOnAccountRoutes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	token, err := platform.EnsureDaemonToken()
	if err != nil {
		t.Fatal(err)
	}

	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get(platform.DaemonTokenHeader)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer srv.Close()

	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient(base, srv.Client())
	_, err = client.Whoami(context.Background())
	if err == nil {
		t.Fatal("Whoami succeeded, want unauthorized")
	}
	if got != token {
		t.Fatal("Whoami did not send the local daemon token")
	}
}

func TestIsLocalDaemonHostAndAttachToken(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	token, err := platform.EnsureDaemonToken()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		rawURL    string
		wantLocal bool
	}{
		{"http://localhost:11434", true},
		{"http://127.0.0.1:11434", true},
		{"http://[::1]:11434", true},
		{"http://0.0.0.0:11434", true},
		{"http://[::]:11434", true},
		{"https://example.com", false},
		{"http://10.0.0.1:11434", false},
	}

	for _, tc := range cases {
		base, err := url.Parse(tc.rawURL)
		if err != nil {
			t.Fatalf("url.Parse(%q): %v", tc.rawURL, err)
		}
		if got := IsLocalDaemonHost(base.Hostname()); got != tc.wantLocal {
			t.Errorf("IsLocalDaemonHost(%q) = %v, want %v", base.Hostname(), got, tc.wantLocal)
		}
		client := NewClient(base, http.DefaultClient)
		req, err := http.NewRequest(http.MethodPost, tc.rawURL+"/api/me", nil)
		if err != nil {
			t.Fatal(err)
		}
		client.attachDaemonToken(req, "/api/me")
		got := req.Header.Get(platform.DaemonTokenHeader)
		if tc.wantLocal && got != token {
			t.Errorf("%s: expected daemon token, got %q", tc.rawURL, got)
		}
		if !tc.wantLocal && got != "" {
			t.Errorf("%s: leaked daemon token %q", tc.rawURL, got)
		}
	}
}

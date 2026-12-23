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

package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFlowRejectsIllegalVerificationHost(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/device", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"device_code":               "dc_susan_secretvalue",
			"user_code":                 "K7PX-3MQD",
			"verification_uri":          "https://evil.example/device",
			"verification_uri_complete": "https://evil.example/device?user_code=K7PX-3MQD",
			"expires_in":                900,
			"interval":                  5,
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	setupTestEnv(t, srv.URL)

	var wr waitRecorder
	m := testManager(t, srv.URL, &wr)

	status, err := m.Start(context.Background(), "Susan CLI", false)
	if err == nil {
		t.Fatal("Start succeeded with an illegal verification host")
	}
	if status.State != StateFailed {
		t.Errorf("state = %q, want failed", status.State)
	}
	if status.VerificationURI != "" || status.VerificationURIComplete != "" {
		t.Errorf("failed flow leaked verification URLs: %+v", status)
	}
	if status.UserCode != "" {
		t.Errorf("failed flow leaked user_code %q", status.UserCode)
	}
}

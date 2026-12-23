package platform

import (
	"errors"
	"os"
	"testing"
	"time"
)

func TestSaveCredentialsFailsWhenHardeningFails(t *testing.T) {
	setupTestEnv(t, "http://localhost:8000")

	orig := hardenPrivateFileFn
	hardenPrivateFileFn = func(string) error {
		return errors.New("injected DACL failure")
	}
	t.Cleanup(func() { hardenPrivateFileFn = orig })

	err := SaveCredentials(&Credentials{
		CloudHost:    "http://localhost:8000",
		AccessToken:  "a",
		RefreshToken: "r",
		ExpiresAt:    time.Now().Add(time.Hour),
	})
	if err == nil {
		t.Fatal("SaveCredentials succeeded after hardening failure")
	}

	path, pathErr := CredentialsPath()
	if pathErr != nil {
		t.Fatal(pathErr)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatal("auth.json was written even though hardening failed")
	}

	cred, loadErr := LoadCredentials()
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if cred != nil {
		t.Fatal("usable credentials were loaded after a failed save")
	}
}

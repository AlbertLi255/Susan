package platform

import (
	"os"
	"runtime"
	"testing"
)

func TestEnsureDaemonTokenCreatesPrivateFile(t *testing.T) {
	setupTestEnv(t, "http://127.0.0.1:8000")

	token, err := EnsureDaemonToken()
	if err != nil {
		t.Fatal(err)
	}
	if token == "" {
		t.Fatal("EnsureDaemonToken returned empty token")
	}

	again, err := EnsureDaemonToken()
	if err != nil {
		t.Fatal(err)
	}
	if again != token {
		t.Fatal("EnsureDaemonToken rotated an existing token")
	}

	if !DaemonTokenMatches(token) {
		t.Fatal("DaemonTokenMatches rejected the created token")
	}
	if DaemonTokenMatches("wrong-token") {
		t.Fatal("DaemonTokenMatches accepted a wrong token")
	}

	path, err := DaemonTokenPath()
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("daemon.token permissions = %04o, want 0600", perm)
		}
	}
}

func TestLoadDaemonTokenRejectsWidePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not used on Windows")
	}
	setupTestEnv(t, "http://127.0.0.1:8000")

	token, err := EnsureDaemonToken()
	if err != nil {
		t.Fatal(err)
	}
	path, err := DaemonTokenPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := LoadDaemonToken()
	if err != nil {
		t.Fatal(err)
	}
	if got != token {
		t.Fatal("LoadDaemonToken changed the token while tightening")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("daemon.token permissions after tighten = %04o, want 0600", perm)
	}
}

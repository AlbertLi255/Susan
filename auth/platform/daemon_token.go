package platform

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DaemonTokenHeader is the local header that authenticates callers of the
// daemon account routes (/api/me, /api/signout, /api/signin/device,
// /api/balance, /api/usage). It is not Authorization, which is already used
// for cloud request signing.
const DaemonTokenHeader = "X-Susan-Daemon-Token"

const daemonTokenFile = "daemon.token"
const daemonTokenBytes = 32

// DaemonTokenPath returns ~/.susan/daemon.token.
func DaemonTokenPath() (string, error) {
	dir, err := SusanDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, daemonTokenFile), nil
}

// EnsureDaemonToken creates ~/.susan/daemon.token when missing and tightens
// permissions on the directory and file. The token value is never logged.
func EnsureDaemonToken() (string, error) {
	if _, err := EnsureSusanDir(); err != nil {
		return "", err
	}
	path, err := DaemonTokenPath()
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(path); err != nil {
		if !os.IsNotExist(err) {
			return "", err
		}
		token, err := newDaemonToken()
		if err != nil {
			return "", err
		}
		if err := writeDaemonToken(path, token); err != nil {
			return "", err
		}
		return token, nil
	}

	if err := EnsurePrivateFile(path); err != nil {
		return "", err
	}
	return LoadDaemonToken()
}

// LoadDaemonToken reads ~/.susan/daemon.token. Callers must not log the value.
func LoadDaemonToken() (string, error) {
	path, err := DaemonTokenPath()
	if err != nil {
		return "", err
	}
	if err := EnsurePrivateFile(path); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("daemon token file is empty")
	}
	return token, nil
}

// DaemonTokenMatches reports whether got is the current daemon token.
func DaemonTokenMatches(got string) bool {
	want, err := LoadDaemonToken()
	if err != nil || want == "" || got == "" {
		return false
	}
	if len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func newDaemonToken() (string, error) {
	buf := make([]byte, daemonTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func writeDaemonToken(path, token string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".daemon.token.tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write([]byte(token + "\n")); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := hardenPrivateFileFn(tmpName); err != nil {
		return fmt.Errorf("could not secure daemon token file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return EnsurePrivateFile(path)
}

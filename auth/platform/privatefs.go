package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// hardenPrivateFileFn is the platform hardener. Tests replace it to simulate
// a Windows DACL failure.
var hardenPrivateFileFn = hardenPrivateFile

// SusanDir returns ~/.susan.
func SusanDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".susan"), nil
}

// EnsureSusanDir creates ~/.susan if needed and tightens its permissions.
// Login refuses to continue when the directory cannot be secured.
func EnsureSusanDir() (string, error) {
	dir, err := SusanDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("creating %s: %w", dir, err)
	}
	if err := EnsurePrivateDir(dir); err != nil {
		return "", err
	}
	for _, name := range []string{"id_ed25519", "auth.json", daemonTokenFile} {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", err
		}
		if err := EnsurePrivateFile(path); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// HardenPrivateFile restricts a credential-like file to the current user
// (POSIX 0600, Windows protected DACL).
func HardenPrivateFile(path string) error {
	return hardenPrivateFileFn(path)
}

// HardenPrivateDir restricts a credential directory to the current user
// (POSIX 0700, Windows protected DACL).
func HardenPrivateDir(path string) error {
	return hardenPrivateDir(path)
}

// EnsurePrivateFile tightens a file when permissions are too wide. Failure
// means the file must not be used for login.
func EnsurePrivateFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", path)
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm&0o077 == 0 {
			return nil
		}
	}
	if err := hardenPrivateFileFn(path); err != nil {
		return fmt.Errorf("could not tighten permissions on %s: %w", path, err)
	}
	return nil
}

// EnsurePrivateDir tightens a directory when permissions are too wide.
func EnsurePrivateDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm&0o077 == 0 {
			return nil
		}
	}
	if err := hardenPrivateDir(path); err != nil {
		return fmt.Errorf("could not tighten permissions on %s: %w", path, err)
	}
	return nil
}

// EnsurePrivateKey tightens ~/.susan and id_ed25519. A missing key is not an
// error; callers that need the key still fail later when reading it.
func EnsurePrivateKey() error {
	dir, err := EnsureSusanDir()
	if err != nil {
		return err
	}
	keyPath := filepath.Join(dir, "id_ed25519")
	if _, err := os.Stat(keyPath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return EnsurePrivateFile(keyPath)
}

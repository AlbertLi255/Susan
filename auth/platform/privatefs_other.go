//go:build !windows

package platform

import "os"

func hardenPrivateFile(path string) error {
	return os.Chmod(path, 0o600)
}

func hardenPrivateDir(path string) error {
	return os.Chmod(path, 0o700)
}

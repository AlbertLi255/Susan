//go:build windows

package platform

func hardenPrivateFile(path string) error {
	return hardenCredentialsFile(path)
}

func hardenPrivateDir(path string) error {
	return hardenCredentialsDir(path)
}

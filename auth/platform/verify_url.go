package platform

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/ollama/ollama/envconfig"
)

const defaultSusanDotCom = "https://www.hisusan.cn"

// ValidateVerificationURL checks a Device Flow login verification URL. Only
// the host is restricted: the current SUSAN_CLOUD_HOST, SUSAN_DOT_COM /
// SUSAN_DOT_COM_URL, and local debug hosts localhost and 127.0.0.1.
func ValidateVerificationURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("verification URL is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("verification URL is invalid: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("verification URL scheme %q is not allowed", u.Scheme)
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return fmt.Errorf("verification URL host is empty")
	}
	if !AllowedVerificationHost(host) {
		return fmt.Errorf("verification URL host %q is not allowed", host)
	}
	return nil
}

// AllowedVerificationHost reports whether host may appear on a login
// verification URL.
func AllowedVerificationHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return false
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host == "localhost" || host == "127.0.0.1" {
		return true
	}
	for _, allowed := range AllowedVerificationHosts() {
		if host == allowed {
			return true
		}
	}
	return false
}

// AllowedVerificationHosts returns the lowercased non-loopback hostnames
// permitted for Device Flow verification URLs (CloudHost and runtime
// SUSAN_DOT_COM_URL / default domain).
func AllowedVerificationHosts() []string {
	hosts := make([]string, 0, 3)
	if cloud := envconfig.CloudHost(); cloud != nil {
		if h := strings.ToLower(cloud.Hostname()); h != "" {
			hosts = append(hosts, h)
		}
	}
	dotcom := strings.TrimSpace(os.Getenv("SUSAN_DOT_COM_URL"))
	if dotcom == "" {
		dotcom = defaultSusanDotCom
	}
	if u, err := url.Parse(dotcom); err == nil {
		if h := strings.ToLower(u.Hostname()); h != "" {
			hosts = append(hosts, h)
		}
	} else if h := strings.ToLower(dotcom); h != "" {
		hosts = append(hosts, h)
	}
	return hosts
}

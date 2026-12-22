package model

import (
	"net"
	"strings"
)

// HisusanRegistryHost is Susan's own model registry. Pull and push to the
// Ollama registry stay on registry.ollama.ai. Push to this host is not
// implemented yet.
const HisusanRegistryHost = "registry.hisusan.cn"

// HisusanPushDevelopingMessage is shown when a push targets HisusanRegistryHost.
const HisusanPushDevelopingMessage = "Pushing to registry.hisusan.cn is in development. Please wait."

// IsHisusanRegistryHost reports whether host is the Susan registry.
// A port, if present, is ignored. Matching is case-insensitive.
func IsHisusanRegistryHost(host string) bool {
	host = strings.TrimSpace(host)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.EqualFold(host, HisusanRegistryHost)
}

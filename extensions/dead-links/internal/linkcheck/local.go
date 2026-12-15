package linkcheck

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// In a container, the owner's own computer and network look different:
// localhost is the container itself, and a name only the owner's network
// knows may not resolve. A failure there says nothing about the page.

// isLoopback is a host that means the computer asking.
func isLoopback(host string) bool {
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsUnspecified()
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	return host == "localhost" || strings.HasSuffix(host, ".localhost")
}

// localSuffixes end the names a home or an office network gives.
var localSuffixes = []string{".local", ".lan", ".home", ".internal", ".home.arpa"}

// isLocal is a host of the owner's own computer or network.
func isLocal(host string) bool {
	if isLoopback(host) {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsPrivate() || ip.IsLinkLocalUnicast()
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	for _, suffix := range localSuffixes {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return host != "" && !strings.Contains(host, ".")
}

// failedHost is the host a request failed at: after a redirect, not the
// address asked first.
func failedHost(address string, err error) string {
	var at *url.Error
	if errors.As(err, &at) {
		if host := hostOf(at.URL); host != "" {
			return host
		}
	}
	return hostOf(address)
}

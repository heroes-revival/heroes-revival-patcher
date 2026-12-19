// Package address checks the server address the player gives and finds the
// original one inside the game.
package address

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"strconv"
)

// Parse splits an address like "http://192.168.0.20:18080" into its host and
// port (80 when left out). Nothing else is allowed in it.
func Parse(address string) (host, port string, err error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" || u.Host == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", "", fmt.Errorf("%q must look like http://192.168.0.20:18080 (http, an address, an optional port, nothing else)", address)
	}
	host, port = u.Hostname(), u.Port()
	if port == "" {
		port = "80"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", "", fmt.Errorf("port %q is not a valid port number", port)
	}
	if net.ParseIP(host) == nil && !validHostName(host) {
		return "", "", fmt.Errorf("%q is not a valid address or host name", host)
	}
	return host, port, nil
}

func validHostName(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	for _, c := range h {
		if !(c == '-' || c == '.' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return true
}

// Locate finds the zero-ended "http://..." texts of the given length whose
// SHA-256 matches, and returns each distinct one. This lets the rules name the
// original address by fingerprint only.
func Locate(data []byte, length int, fingerprint string) []string {
	seen := map[string]bool{}
	var list []string
	prefix := []byte("http://")
	for start := 0; ; {
		i := bytes.Index(data[start:], prefix)
		if i < 0 {
			return list
		}
		at := start + i
		start = at + 1
		end := at + length
		if (at > 0 && data[at-1] != 0) || end >= len(data) || data[end] != 0 {
			continue
		}
		text := string(data[at:end])
		sum := sha256.Sum256([]byte(text))
		if hex.EncodeToString(sum[:]) == fingerprint && !seen[text] {
			seen[text] = true
			list = append(list, text)
		}
	}
}

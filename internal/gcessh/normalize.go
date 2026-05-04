package gcessh

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/crypto/ssh"
)

// NormalizeLinuxUsername validates a Linux username for ssh-keys metadata.
func NormalizeLinuxUsername(raw string) (string, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return "", fmt.Errorf("Linux username is required")
	}
	if len(raw) > 32 {
		return "", fmt.Errorf("Linux username must be at most 32 characters")
	}
	for i, r := range raw {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' {
				return "", fmt.Errorf("Linux username must start with a letter or underscore")
			}
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			continue
		}
		return "", fmt.Errorf("Linux username may only contain letters, digits, underscore, and hyphen")
	}
	return raw, nil
}

// NormalizePublicKeyLine extracts and validates the first SSH authorized_key line from pasted input.
func NormalizePublicKeyLine(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r", "")
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line)); err != nil {
			return "", fmt.Errorf("invalid SSH public key line: %v", err)
		}
		return line, nil
	}
	return "", fmt.Errorf("no SSH public key found in input")
}

// SafeFilename reduces a string to a safe filename fragment.
func SafeFilename(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "conn"
	}
	re := regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
	return strings.Trim(re.ReplaceAllString(s, "-"), "-")
}

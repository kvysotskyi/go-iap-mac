package gcessh

import (
	"strings"

	"google.golang.org/api/compute/v1"
)

const (
	metadataSSHKeys  = "ssh-keys"
	metadataOSLogin  = "enable-oslogin"
)

// MergeSSHKeysMetadata appends username:pubLine to the ssh-keys metadata value.
func MergeSSHKeysMetadata(meta *compute.Metadata, username, pubLine string) string {
	entry := username + ":" + pubLine
	if meta == nil || meta.Items == nil {
		return strings.TrimSpace(entry)
	}
	var existing string
	for _, item := range meta.Items {
		if item.Key == metadataSSHKeys && item.Value != nil {
			existing = *item.Value
			break
		}
	}
	existing = strings.TrimSpace(existing)
	if existing == "" {
		return entry
	}
	return existing + "\n" + entry
}

// InstanceUsesOSLogin reports whether instance metadata enables OS Login.
func InstanceUsesOSLogin(meta *compute.Metadata) bool {
	if meta == nil || meta.Items == nil {
		return false
	}
	for _, item := range meta.Items {
		if item.Key == metadataOSLogin && item.Value != nil {
			v := strings.TrimSpace(strings.ToLower(*item.Value))
			return v == "true"
		}
	}
	return false
}

func strPtr(s string) *string { return &s }

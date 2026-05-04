// GCE instance ssh-keys metadata (Linux favorites). Not named *_linux.go: that suffix is a
// Go build constraint and would exclude this file on darwin/windows.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/crypto/ssh"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/option"
)

const gceMetadataSSHKeys = "ssh-keys"
const gceMetadataOSLogin = "enable-oslogin"

// SSHKeyOperationResult is returned after installing or generating SSH keys.
type SSHKeyOperationResult struct {
	Success        bool   `json:"success"`
	Error          string `json:"error,omitempty"`
	LinuxUsername  string `json:"linuxUsername,omitempty"`
	PublicKeyLine  string `json:"publicKeyLine,omitempty"`
	PrivateKeyPath string `json:"privateKeyPath,omitempty"`
	PublicKeyPath  string `json:"publicKeyPath,omitempty"`
}

// InstallSSHPublicKeyOnInstance appends a public key to the instance `ssh-keys` metadata (Linux connections only).
func (a *App) InstallSSHPublicKeyOnInstance(connectionID, linuxUsername, publicKey string) SSHKeyOperationResult {
	conn, err := a.getFavoriteByID(connectionID)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: err.Error()}
	}
	if conn.Platform != "linux" {
		return SSHKeyOperationResult{Success: false, Error: "SSH key install applies to Linux connections only"}
	}

	user, err := normalizeLinuxUsername(linuxUsername)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: err.Error()}
	}

	pubLine, err := normalizePublicKeyLine(publicKey)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: err.Error()}
	}

	r := a.installPubLineForConn(conn, user, pubLine)
	if !r.Success {
		return r
	}
	r.LinuxUsername = user
	r.PublicKeyLine = pubLine
	return r
}

// GenerateInstallSSHKeyPair generates an Ed25519 key pair locally, saves it under the app config dir, and installs the public key on the VM.
func (a *App) GenerateInstallSSHKeyPair(connectionID, linuxUsername string) SSHKeyOperationResult {
	conn, err := a.getFavoriteByID(connectionID)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: err.Error()}
	}
	if conn.Platform != "linux" {
		return SSHKeyOperationResult{Success: false, Error: "SSH key install applies to Linux connections only"}
	}

	user, err := normalizeLinuxUsername(linuxUsername)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: err.Error()}
	}

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: fmt.Sprintf("generate key: %v", err)}
	}

	pub, err := ssh.NewPublicKey(priv.Public().(ed25519.PublicKey))
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: fmt.Sprintf("public key: %v", err)}
	}
	pubLine := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))

	block, err := ssh.MarshalPrivateKey(priv, "iap-tunnel-manager")
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: fmt.Sprintf("encode private key: %v", err)}
	}

	dir := filepath.Join(a.getConfigDir(), "ssh")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return SSHKeyOperationResult{Success: false, Error: fmt.Sprintf("mkdir: %v", err)}
	}

	base := fmt.Sprintf("iap_%s_%s", safeFilename(conn.InstanceName), safeFilename(conn.ID))
	privPath := filepath.Join(dir, base+"_ed25519")
	pubPath := filepath.Join(dir, base+"_ed25519.pub")

	if err := os.WriteFile(privPath, pem.EncodeToMemory(block), 0600); err != nil {
		return SSHKeyOperationResult{Success: false, Error: fmt.Sprintf("write private key: %v", err)}
	}
	if err := os.WriteFile(pubPath, []byte(pubLine+"\n"), 0644); err != nil {
		return SSHKeyOperationResult{Success: false, Error: fmt.Sprintf("write public key: %v", err)}
	}

	install := a.installPubLineForConn(conn, user, pubLine)
	if !install.Success {
		return install
	}

	install.PrivateKeyPath = privPath
	install.PublicKeyPath = pubPath
	_ = a.SetConnectionSSHIdentity(connectionID, privPath)
	return install
}

func (a *App) getFavoriteByID(connectionID string) (*Favorite, error) {
	a.configMu.RLock()
	defer a.configMu.RUnlock()
	if a.config == nil || a.config.Favorites == nil {
		return nil, fmt.Errorf("connection not found")
	}
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			f := a.config.Favorites[i]
			return &f, nil
		}
	}
	return nil, fmt.Errorf("connection not found")
}

func (a *App) installPubLineForConn(conn *Favorite, user, pubLine string) SSHKeyOperationResult {
	ctx := context.Background()
	svc, err := compute.NewService(ctx, option.WithTokenSource(a.tokenSource))
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: fmt.Sprintf("compute client: %v", err)}
	}

	zone := normalizeZone(conn.Zone)
	inst, err := svc.Instances.Get(conn.ProjectID, zone, conn.InstanceName).Do()
	if err != nil {
		return translateSSHMetadataErr(err)
	}

	if instanceUsesOSLogin(inst.Metadata) {
		return SSHKeyOperationResult{
			Success: false,
			Error:   "This VM has OS Login enabled. Use gcloud OS Login to add SSH keys (metadata ssh-keys is not used). Example: gcloud compute os-login ssh-keys add --key-file=~/.ssh/id_ed25519.pub",
		}
	}

	meta := inst.Metadata
	if meta == nil {
		meta = &compute.Metadata{}
	}
	if meta.Items == nil {
		meta.Items = []*compute.MetadataItems{}
	}

	newKeysVal := mergeSSHKeysMetadata(meta, user, pubLine)

	found := false
	for i, item := range meta.Items {
		if item.Key == gceMetadataSSHKeys {
			meta.Items[i].Value = stringPtr(newKeysVal)
			found = true
			break
		}
	}
	if !found {
		meta.Items = append(meta.Items, &compute.MetadataItems{
			Key:   gceMetadataSSHKeys,
			Value: stringPtr(newKeysVal),
		})
	}

	_, err = svc.Instances.SetMetadata(conn.ProjectID, zone, conn.InstanceName, meta).Do()
	if err != nil {
		return translateSSHMetadataErr(err)
	}

	return SSHKeyOperationResult{
		Success:       true,
		LinuxUsername: user,
		PublicKeyLine: pubLine,
	}
}

func mergeSSHKeysMetadata(meta *compute.Metadata, username, pubLine string) string {
	var existing string
	for _, item := range meta.Items {
		if item.Key == gceMetadataSSHKeys && item.Value != nil {
			existing = *item.Value
			break
		}
	}
	entry := username + ":" + pubLine
	existing = strings.TrimSpace(existing)
	if existing == "" {
		return entry
	}
	return existing + "\n" + entry
}

func instanceUsesOSLogin(meta *compute.Metadata) bool {
	if meta == nil || meta.Items == nil {
		return false
	}
	for _, item := range meta.Items {
		if item.Key == gceMetadataOSLogin && item.Value != nil {
			v := strings.TrimSpace(strings.ToLower(*item.Value))
			return v == "true"
		}
	}
	return false
}

func normalizePublicKeyLine(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r", "")
	// Allow paste of full line or multiple lines — take first non-empty line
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

func normalizeLinuxUsername(raw string) (string, error) {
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

func safeFilename(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "conn"
	}
	re := regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
	return strings.Trim(re.ReplaceAllString(s, "-"), "-")
}

func normalizeZone(zone string) string {
	if strings.Contains(zone, "/") {
		parts := strings.Split(zone, "/")
		return parts[len(parts)-1]
	}
	return zone
}

func translateSSHMetadataErr(err error) SSHKeyOperationResult {
	msg := err.Error()
	if strings.Contains(msg, "403") || strings.Contains(msg, "Forbidden") {
		return SSHKeyOperationResult{
			Success: false,
			Error:   "Permission denied. You need compute.instances.setMetadata (or equivalent) on this VM.",
		}
	}
	return SSHKeyOperationResult{Success: false, Error: msg}
}

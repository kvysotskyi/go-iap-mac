package gcessh

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
	"github.com/kvysotskyi/go-iap/internal/gcp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/oauth2"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/option"
)

// InstallPublicKeyOnConnection validates input and appends the key line to instance ssh-keys metadata.
func InstallPublicKeyOnConnection(ctx context.Context, ts oauth2.TokenSource, conn *appconfig.Favorite, linuxUsername, publicKey string) OperationResult {
	if conn.Platform != "linux" {
		return OperationResult{Success: false, Error: "SSH key install applies to Linux connections only"}
	}
	user, err := NormalizeLinuxUsername(linuxUsername)
	if err != nil {
		return OperationResult{Success: false, Error: err.Error()}
	}
	pubLine, err := NormalizePublicKeyLine(publicKey)
	if err != nil {
		return OperationResult{Success: false, Error: err.Error()}
	}
	r := installPubLineForConn(ctx, ts, conn, user, pubLine)
	if !r.Success {
		return r
	}
	r.LinuxUsername = user
	r.PublicKeyLine = pubLine
	return r
}

// GenerateInstallKeyPair creates an Ed25519 key pair on disk under configDir/ssh and installs the public key.
// saveIdentity is called with the connection id and private key path after a successful metadata update (e.g. persist path in app config).
func GenerateInstallKeyPair(ctx context.Context, ts oauth2.TokenSource, configDir string, conn *appconfig.Favorite, linuxUsername string, saveIdentity func(connectionID, privPath string) error) OperationResult {
	if conn.Platform != "linux" {
		return OperationResult{Success: false, Error: "SSH key install applies to Linux connections only"}
	}
	user, err := NormalizeLinuxUsername(linuxUsername)
	if err != nil {
		return OperationResult{Success: false, Error: err.Error()}
	}

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return OperationResult{Success: false, Error: fmt.Sprintf("generate key: %v", err)}
	}

	pub, err := ssh.NewPublicKey(priv.Public().(ed25519.PublicKey))
	if err != nil {
		return OperationResult{Success: false, Error: fmt.Sprintf("public key: %v", err)}
	}
	pubLine := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))

	block, err := ssh.MarshalPrivateKey(priv, "iap-tunnel-manager")
	if err != nil {
		return OperationResult{Success: false, Error: fmt.Sprintf("encode private key: %v", err)}
	}

	dir := filepath.Join(configDir, "ssh")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return OperationResult{Success: false, Error: fmt.Sprintf("mkdir: %v", err)}
	}

	base := fmt.Sprintf("iap_%s_%s", SafeFilename(conn.InstanceName), SafeFilename(conn.ID))
	privPath := filepath.Join(dir, base+"_ed25519")
	pubPath := filepath.Join(dir, base+"_ed25519.pub")

	if err := os.WriteFile(privPath, pem.EncodeToMemory(block), 0600); err != nil {
		return OperationResult{Success: false, Error: fmt.Sprintf("write private key: %v", err)}
	}
	if err := os.WriteFile(pubPath, []byte(pubLine+"\n"), 0644); err != nil {
		return OperationResult{Success: false, Error: fmt.Sprintf("write public key: %v", err)}
	}

	install := installPubLineForConn(ctx, ts, conn, user, pubLine)
	if !install.Success {
		return install
	}

	install.PrivateKeyPath = privPath
	install.PublicKeyPath = pubPath
	if saveIdentity != nil {
		_ = saveIdentity(conn.ID, privPath)
	}
	return install
}

func installPubLineForConn(ctx context.Context, ts oauth2.TokenSource, conn *appconfig.Favorite, user, pubLine string) OperationResult {
	svc, err := compute.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return OperationResult{Success: false, Error: fmt.Sprintf("compute client: %v", err)}
	}

	zone := gcp.NormalizeInstanceZone(conn.Zone)
	inst, err := svc.Instances.Get(conn.ProjectID, zone, conn.InstanceName).Do()
	if err != nil {
		return translateMetadataErr(err)
	}

	if InstanceUsesOSLogin(inst.Metadata) {
		return OperationResult{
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

	newKeysVal := MergeSSHKeysMetadata(meta, user, pubLine)

	found := false
	for i, item := range meta.Items {
		if item.Key == metadataSSHKeys {
			meta.Items[i].Value = strPtr(newKeysVal)
			found = true
			break
		}
	}
	if !found {
		meta.Items = append(meta.Items, &compute.MetadataItems{
			Key:   metadataSSHKeys,
			Value: strPtr(newKeysVal),
		})
	}

	_, err = svc.Instances.SetMetadata(conn.ProjectID, zone, conn.InstanceName, meta).Do()
	if err != nil {
		return translateMetadataErr(err)
	}

	return OperationResult{
		Success:       true,
		LinuxUsername: user,
		PublicKeyLine: pubLine,
	}
}

func translateMetadataErr(err error) OperationResult {
	msg := err.Error()
	if strings.Contains(msg, "403") || strings.Contains(msg, "Forbidden") {
		return OperationResult{
			Success: false,
			Error:   "Permission denied. You need compute.instances.setMetadata (or equivalent) on this VM.",
		}
	}
	return OperationResult{Success: false, Error: msg}
}

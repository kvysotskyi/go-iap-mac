package ui

import (
	"fmt"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
	"github.com/kvysotskyi/go-iap/internal/gcessh"
)

// InstallSSHPublicKeyOnInstance appends a public key to the instance ssh-keys metadata (Linux connections only).
func (a *App) InstallSSHPublicKeyOnInstance(connectionID, linuxUsername, publicKey string) SSHKeyOperationResult {
	conn, err := a.getFavoriteByID(connectionID)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: err.Error()}
	}
	if a.tokenSource == nil {
		return SSHKeyOperationResult{Success: false, Error: "not authenticated"}
	}
	return gcessh.InstallPublicKeyOnConnection(a.ctx, a.tokenSource, conn, linuxUsername, publicKey)
}

// GenerateInstallSSHKeyPair generates an Ed25519 key pair locally, saves it under the app config dir, and installs the public key on the VM.
func (a *App) GenerateInstallSSHKeyPair(connectionID, linuxUsername string) SSHKeyOperationResult {
	conn, err := a.getFavoriteByID(connectionID)
	if err != nil {
		return SSHKeyOperationResult{Success: false, Error: err.Error()}
	}
	if a.tokenSource == nil {
		return SSHKeyOperationResult{Success: false, Error: "not authenticated"}
	}
	return gcessh.GenerateInstallKeyPair(a.ctx, a.tokenSource, a.getConfigDir(), conn, linuxUsername, func(id, privPath string) error {
		return a.SetConnectionSSHIdentity(id, privPath)
	})
}

func (a *App) getFavoriteByID(connectionID string) (*appconfig.Favorite, error) {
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

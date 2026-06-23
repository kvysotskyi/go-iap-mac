package ui

import (
	"fmt"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
	"github.com/kvysotskyi/go-iap/internal/gcp"
	"github.com/kvysotskyi/go-iap/internal/winapp"
)

func (a *App) GenerateWindowsPassword(req WindowsPasswordRequest) WindowsPasswordResult {
	a.configMu.RLock()
	var conn *appconfig.Favorite
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == req.ConnectionID {
			conn = &a.config.Favorites[i]
			break
		}
	}
	a.configMu.RUnlock()

	if conn == nil {
		return WindowsPasswordResult{
			Success: false,
			Error:   "Connection not found",
		}
	}

	if conn.Platform == "linux" {
		return WindowsPasswordResult{
			Success: false,
			Error:   "Windows password generation applies to Windows VMs only",
		}
	}

	username := req.Username
	if username == "" {
		username = "Administrator"
	}

	if a.tokenSource == nil {
		return WindowsPasswordResult{Success: false, Error: "not authenticated"}
	}

	password, err := gcp.ResetWindowsPasswordViaGuestAgent(a.ctx, a.tokenSource, conn.ProjectID, conn.Zone, conn.InstanceName, username)
	if err != nil {
		return WindowsPasswordResult{
			Success: false,
			Error:   err.Error(),
		}
	}

	result := WindowsPasswordResult{
		Success:  true,
		Username: username,
		Password: password,
	}

	a.configMu.Lock()
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == req.ConnectionID {
			a.config.Favorites[i].Username = username
			break
		}
	}
	a.configMu.Unlock()
	a.saveConfig()

	if req.SaveToKeychain {
		zoneShort := gcp.NormalizeInstanceZone(conn.Zone)
		keychainAccount := fmt.Sprintf("%s/%s/%s/%s", conn.ProjectID, zoneShort, conn.InstanceName, username)
		err := a.saveToKeychain(KeychainService, keychainAccount, password)
		if err == nil {
			result.KeychainSaved = true
		}
	}

	if req.UpdateBookmark {
		status := a.CheckWindowsApp()
		localPort := rdpLocalPort(conn)
		if status.Installed && localPort > 0 {
			bookmarkResult := a.createOrUpdateBookmarkWithCreds(conn, localPort, username, password)
			if bookmarkResult.Success {
				result.BookmarkUpdated = true
				a.configMu.Lock()
				for i := range a.config.Favorites {
					if a.config.Favorites[i].ID == req.ConnectionID {
						a.config.Favorites[i].HasBookmark = true
						a.config.Favorites[i].BookmarkHasCreds = true
						break
					}
				}
				a.configMu.Unlock()
				a.saveConfig()
			}
		}
	}

	return result
}

// rdpLocalPort returns the saved local port for the RDP mapping (remote 3389),
// falling back to the first mapping if none is RDP-specific.
func rdpLocalPort(conn *appconfig.Favorite) int {
	for _, pm := range conn.PortMappings {
		if pm.RemotePort == 3389 {
			return pm.LocalPort
		}
	}
	if len(conn.PortMappings) > 0 {
		return conn.PortMappings[0].LocalPort
	}
	return 0
}

func (a *App) createOrUpdateBookmarkWithCreds(conn *appconfig.Favorite, localPort int, username, password string) BookmarkResult {
	bookmarkID := conn.ID
	hostname := fmt.Sprintf("localhost:%d", localPort)
	output, err := winapp.WriteBookmarkWithCredentials(bookmarkID, hostname, conn.InstanceName, conn.ProjectID, username, password)
	if err != nil {
		return BookmarkResult{
			Success:    false,
			BookmarkID: bookmarkID,
			Error:      fmt.Sprintf("Failed to create bookmark: %v - %s", err, output),
		}
	}
	return BookmarkResult{Success: true, BookmarkID: bookmarkID}
}

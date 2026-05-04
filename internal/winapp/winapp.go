package winapp

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
)

const (
	// AppBundlePath is the path to Windows App on macOS.
	AppBundlePath = "/Applications/Windows App.app"
	// CLIPath is the Windows App CLI executable.
	CLIPath = "/Applications/Windows App.app/Contents/MacOS/Windows App"
	// BookmarkGroup is the bookmark group name for IAP tunnels.
	BookmarkGroup = "IAP Tunnels"
)

// InstallStatus reports whether Windows App and its CLI are usable.
type InstallStatus struct {
	Installed bool
	Path      string
	Error     string
}

// CheckInstallation verifies the app bundle and CLI exist.
func CheckInstallation() InstallStatus {
	_, err := os.Stat(AppBundlePath)
	if os.IsNotExist(err) {
		return InstallStatus{
			Installed: false,
			Error:     "Windows App not found. Install it from the Mac App Store to enable RDP bookmark integration.",
		}
	}
	if err != nil {
		return InstallStatus{
			Installed: false,
			Error:     fmt.Sprintf("Error checking Windows App: %v", err),
		}
	}
	if _, err := os.Stat(CLIPath); err != nil {
		return InstallStatus{
			Installed: false,
			Error:     "Windows App found but CLI not accessible",
		}
	}
	return InstallStatus{Installed: true, Path: AppBundlePath}
}

// Open launches Windows App via macOS open(1).
func Open() error {
	st := CheckInstallation()
	if !st.Installed {
		return fmt.Errorf("%s", st.Error)
	}
	return exec.Command("open", "-a", "Windows App").Run()
}

// StableBookmarkID returns a deterministic numeric bookmark id for project/vm/zone.
func StableBookmarkID(projectID, vmName, zone string) string {
	data := fmt.Sprintf("%s:%s:%s", projectID, vmName, zone)
	hash := sha256.Sum256([]byte(data))
	hashHex := hex.EncodeToString(hash[:8])
	numericID := ""
	for i := 0; i < len(hashHex) && len(numericID) < 7; i++ {
		c := hashHex[i]
		if c >= '0' && c <= '9' {
			numericID += string(c)
		} else {
			numericID += string('0' + (c - 'a'))
		}
	}
	for len(numericID) < 7 {
		numericID += "0"
	}
	return numericID
}

// WriteBookmark creates or updates a bookmark (no credentials).
func WriteBookmark(bookmarkID, hostname, friendlyName string) (string, error) {
	cmd := exec.Command(CLIPath,
		"--script", "bookmark", "write", bookmarkID,
		"--hostname", hostname,
		"--friendlyname", friendlyName,
		"--group", BookmarkGroup,
		"--fullscreen", "false",
		"--autoreconnect", "true",
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// WriteBookmarkWithCredentials creates or updates a bookmark including username/password.
func WriteBookmarkWithCredentials(bookmarkID, hostname, friendlyName, username, password string) (string, error) {
	cmd := exec.Command(CLIPath,
		"--script", "bookmark", "write", bookmarkID,
		"--hostname", hostname,
		"--username", username,
		"--password", password,
		"--friendlyname", friendlyName,
		"--group", BookmarkGroup,
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// DeleteBookmark removes a bookmark by id.
func DeleteBookmark(bookmarkID string) (string, error) {
	cmd := exec.Command(CLIPath, "--script", "bookmark", "delete", bookmarkID)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

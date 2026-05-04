package ui

import (
	"fmt"
	"time"

	"github.com/kvysotskyi/go-iap/internal/winapp"
)

func (a *App) CheckWindowsApp() WindowsAppStatus {
	st := winapp.CheckInstallation()
	return WindowsAppStatus{
		Installed: st.Installed,
		Path:      st.Path,
		Error:     st.Error,
	}
}

func (a *App) GenerateBookmarkID(projectID, vmName, zone string) string {
	return winapp.StableBookmarkID(projectID, vmName, zone)
}

func (a *App) CreateWindowsAppBookmark(projectID, vmName, zone string, localPort int) BookmarkResult {
	st := winapp.CheckInstallation()
	if !st.Installed {
		return BookmarkResult{Success: false, Error: st.Error}
	}
	bookmarkID := winapp.StableBookmarkID(projectID, vmName, zone)
	friendlyName := fmt.Sprintf("IAP: %s (%s)", vmName, zone)
	hostname := fmt.Sprintf("localhost:%d", localPort)
	output, err := winapp.WriteBookmark(bookmarkID, hostname, friendlyName)
	if err != nil {
		return BookmarkResult{
			Success:    false,
			BookmarkID: bookmarkID,
			Error:      fmt.Sprintf("Failed to create bookmark: %v - %s", err, output),
		}
	}
	return BookmarkResult{Success: true, BookmarkID: bookmarkID}
}

func (a *App) DeleteWindowsAppBookmark(bookmarkID string) BookmarkResult {
	st := winapp.CheckInstallation()
	if !st.Installed {
		return BookmarkResult{Success: false, Error: st.Error}
	}
	output, err := winapp.DeleteBookmark(bookmarkID)
	if err != nil {
		return BookmarkResult{
			Success:    false,
			BookmarkID: bookmarkID,
			Error:      fmt.Sprintf("Failed to delete bookmark: %v - %s", err, output),
		}
	}
	return BookmarkResult{Success: true, BookmarkID: bookmarkID}
}

func (a *App) StartTunnelWithBookmark(projectID, vmName, zone string, localPort int) (*TunnelInfo, error) {
	tunnelInfo, err := a.StartTunnel(projectID, vmName, zone, localPort)
	if err != nil {
		return nil, err
	}

	time.Sleep(100 * time.Millisecond)

	bookmarkResult := a.CreateWindowsAppBookmark(projectID, vmName, zone, tunnelInfo.LocalPort)

	a.tunnelsMu.Lock()
	if tunnel, ok := a.tunnels[tunnelInfo.ID]; ok {
		tunnel.BookmarkID = bookmarkResult.BookmarkID
		if bookmarkResult.Success {
			tunnel.AddLog(fmt.Sprintf("Windows App bookmark created (ID: %s)", bookmarkResult.BookmarkID))
		} else {
			tunnel.AddLog(fmt.Sprintf("Warning: Failed to create bookmark: %s", bookmarkResult.Error))
		}
	}
	a.tunnelsMu.Unlock()

	return a.GetTunnel(tunnelInfo.ID)
}

func (a *App) OpenWindowsApp() error {
	return winapp.Open()
}

func (a *App) UpdateBookmarkPort(bookmarkID string, projectID, vmName, zone string, localPort int) BookmarkResult {
	return a.CreateWindowsAppBookmark(projectID, vmName, zone, localPort)
}

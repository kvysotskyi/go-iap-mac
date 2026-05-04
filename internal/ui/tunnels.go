package ui

import (
	"context"
	"fmt"
	"net"
	"sort"
	"time"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
	"github.com/kvysotskyi/go-iap/internal/iaptunnel"
)

func (a *App) GetFreePort() (int, error) {
	return iaptunnel.PickEphemeralLocalPort(func(port int) bool { return !a.isPortInUse(port) })
}

func (a *App) isPortInUse(port int) bool {
	a.tunnelsMu.RLock()
	defer a.tunnelsMu.RUnlock()

	for _, t := range a.tunnels {
		if t.LocalPort == port && (t.Status == "running" || t.Status == "starting") {
			return true
		}
	}
	return false
}

func (a *App) GetUsedPorts() []int {
	a.tunnelsMu.RLock()
	defer a.tunnelsMu.RUnlock()

	var ports []int
	for _, t := range a.tunnels {
		if t.Status == "running" || t.Status == "starting" {
			ports = append(ports, t.LocalPort)
		}
	}
	return ports
}

func (a *App) StartTunnel(projectID, vmName, zone string, localPort int) (*TunnelInfo, error) {
	return a.StartTunnelWithRemotePort(projectID, vmName, zone, localPort, 3389)
}

func (a *App) StartTunnelForConnection(connectionID string) (*TunnelInfo, error) {
	a.configMu.RLock()
	var conn *appconfig.Favorite
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			conn = &a.config.Favorites[i]
			break
		}
	}
	a.configMu.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("connection not found")
	}

	if conn.LocalPort == 0 {
		return nil, fmt.Errorf("connection has no assigned port")
	}

	if a.isPortInUse(conn.LocalPort) {
		return nil, fmt.Errorf("port %d is already in use by another tunnel", conn.LocalPort)
	}

	testListener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", conn.LocalPort))
	if err != nil {
		return nil, fmt.Errorf("port %d is not available (may be used by another application)", conn.LocalPort)
	}
	testListener.Close()

	return a.StartTunnelWithRemotePort(conn.ProjectID, conn.InstanceName, conn.Zone, conn.LocalPort, conn.RemotePort)
}

func (a *App) StartTunnelWithRemotePort(projectID, vmName, zone string, localPort, remotePort int) (*TunnelInfo, error) {
	if a.tokenSource == nil {
		return nil, fmt.Errorf("not authenticated")
	}

	tunnelID := fmt.Sprintf("%s-%s-%s-%d", projectID, vmName, zone, time.Now().UnixNano())

	if localPort == 0 {
		var err error
		localPort, err = a.GetFreePort()
		if err != nil {
			return nil, fmt.Errorf("failed to find free port: %w", err)
		}
	} else {
		if a.isPortInUse(localPort) {
			freePort, err := a.GetFreePort()
			if err != nil {
				return nil, fmt.Errorf("port %d is in use by another tunnel, and failed to find alternative: %w", localPort, err)
			}
			return nil, fmt.Errorf("port %d is in use by another tunnel. Suggested alternative: %d", localPort, freePort)
		}
	}

	testListener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", localPort))
	if err != nil {
		return nil, fmt.Errorf("port %d is not available: %w", localPort, err)
	}
	testListener.Close()

	ctx, cancel := context.WithCancel(context.Background())

	tunnel := &Tunnel{
		ID:         tunnelID,
		ProjectID:  projectID,
		VMName:     vmName,
		Zone:       zone,
		LocalPort:  localPort,
		RemotePort: remotePort,
		Status:     "starting",
		StartedAt:  time.Now(),
		Logs:       []string{},
		Cancel:     cancel,
	}

	a.tunnelsMu.Lock()
	a.tunnels[tunnelID] = tunnel
	a.tunnelsMu.Unlock()

	ts := &a.tokenSource
	go iaptunnel.RunListener(ctx, tunnel, ts)

	return tunnel.ToInfo(), nil
}

func (a *App) StopTunnel(tunnelID string) error {
	a.tunnelsMu.Lock()
	defer a.tunnelsMu.Unlock()

	tunnel, ok := a.tunnels[tunnelID]
	if !ok {
		return fmt.Errorf("tunnel not found")
	}

	if tunnel.Cancel != nil {
		tunnel.Cancel()
	}
	if tunnel.Listener != nil {
		tunnel.Listener.Close()
	}

	tunnel.Status = "stopped"
	return nil
}

func (a *App) GetTunnels() []TunnelInfo {
	a.tunnelsMu.RLock()
	defer a.tunnelsMu.RUnlock()

	var tunnels []TunnelInfo
	for _, t := range a.tunnels {
		tunnels = append(tunnels, *t.ToInfo())
	}

	sort.Slice(tunnels, func(i, j int) bool {
		return tunnels[i].StartedAt > tunnels[j].StartedAt
	})

	return tunnels
}

func (a *App) GetActiveTunnels() []TunnelInfo {
	a.tunnelsMu.RLock()
	defer a.tunnelsMu.RUnlock()

	var tunnels []TunnelInfo
	for _, t := range a.tunnels {
		if t.Status == "running" || t.Status == "starting" {
			tunnels = append(tunnels, *t.ToInfo())
		}
	}

	sort.Slice(tunnels, func(i, j int) bool {
		return tunnels[i].StartedAt > tunnels[j].StartedAt
	})

	return tunnels
}

func (a *App) RemoveTunnel(tunnelID string) error {
	a.tunnelsMu.Lock()
	defer a.tunnelsMu.Unlock()

	tunnel, ok := a.tunnels[tunnelID]
	if !ok {
		return fmt.Errorf("tunnel not found")
	}

	if tunnel.Status == "running" || tunnel.Status == "starting" {
		return fmt.Errorf("cannot remove active tunnel, stop it first")
	}

	delete(a.tunnels, tunnelID)
	return nil
}

func (a *App) ClearStoppedTunnels() int {
	a.tunnelsMu.Lock()
	defer a.tunnelsMu.Unlock()

	count := 0
	for id, t := range a.tunnels {
		if t.Status == "stopped" || t.Status == "error" {
			delete(a.tunnels, id)
			count++
		}
	}
	return count
}

func (a *App) GetTunnel(tunnelID string) (*TunnelInfo, error) {
	a.tunnelsMu.RLock()
	defer a.tunnelsMu.RUnlock()

	tunnel, ok := a.tunnels[tunnelID]
	if !ok {
		return nil, fmt.Errorf("tunnel not found")
	}
	return tunnel.ToInfo(), nil
}

func (a *App) StopAllTunnels() int {
	a.tunnelsMu.Lock()
	defer a.tunnelsMu.Unlock()

	count := 0
	for _, t := range a.tunnels {
		if t.Status == "running" || t.Status == "starting" {
			a.stopTunnelInternal(t)
			count++
		}
	}
	return count
}

func (a *App) StopTunnelAndDeleteBookmark(tunnelID string) error {
	a.tunnelsMu.Lock()
	tunnel, ok := a.tunnels[tunnelID]
	if !ok {
		a.tunnelsMu.Unlock()
		return fmt.Errorf("tunnel not found")
	}

	bookmarkID := tunnel.BookmarkID

	a.stopTunnelInternal(tunnel)
	a.tunnelsMu.Unlock()

	if bookmarkID != "" {
		a.DeleteWindowsAppBookmark(bookmarkID)
	}

	return nil
}

func (a *App) getRunningTunnelPort(projectID, vmName, zone string) int {
	a.tunnelsMu.RLock()
	defer a.tunnelsMu.RUnlock()

	for _, t := range a.tunnels {
		if t.ProjectID == projectID && t.VMName == vmName && t.Zone == zone && t.Status == "running" {
			return t.LocalPort
		}
	}
	return 0
}

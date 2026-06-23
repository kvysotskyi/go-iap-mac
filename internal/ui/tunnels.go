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

// StartTunnelForConnection starts the default (first) port mapping for a connection.
// Kept for MCP server backward compatibility.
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
	if len(conn.PortMappings) == 0 {
		return nil, fmt.Errorf("connection has no port mappings")
	}

	pm := conn.PortMappings[0]
	return a.startTunnelForPortMapping(conn, &pm)
}

// StartTunnelForMapping starts the tunnel for a specific port mapping on a connection.
func (a *App) StartTunnelForMapping(connectionID, mappingID string) (*TunnelInfo, error) {
	a.configMu.RLock()
	var conn *appconfig.Favorite
	var pm *appconfig.PortMapping
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID != connectionID {
			continue
		}
		conn = &a.config.Favorites[i]
		for j := range conn.PortMappings {
			if conn.PortMappings[j].ID == mappingID {
				pm = &conn.PortMappings[j]
				break
			}
		}
		break
	}
	a.configMu.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("connection not found")
	}
	if pm == nil {
		return nil, fmt.Errorf("port mapping not found")
	}
	return a.startTunnelForPortMapping(conn, pm)
}

// StartAllTunnelsForConnection starts all port mappings for a connection.
func (a *App) StartAllTunnelsForConnection(connectionID string) ([]TunnelInfo, error) {
	a.configMu.RLock()
	var conn *appconfig.Favorite
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			c := a.config.Favorites[i]
			conn = &c
			break
		}
	}
	a.configMu.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("connection not found")
	}

	var results []TunnelInfo
	for i := range conn.PortMappings {
		pm := conn.PortMappings[i]
		t, err := a.startTunnelForPortMapping(conn, &pm)
		if err != nil {
			continue
		}
		results = append(results, *t)
	}
	return results, nil
}

func (a *App) startTunnelForPortMapping(conn *appconfig.Favorite, pm *appconfig.PortMapping) (*TunnelInfo, error) {
	if pm.LocalPort == 0 {
		return nil, fmt.Errorf("port mapping has no assigned local port")
	}

	if a.isPortInUse(pm.LocalPort) {
		return nil, fmt.Errorf("port %d is already in use by another tunnel", pm.LocalPort)
	}

	testListener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", pm.LocalPort))
	if err != nil {
		return nil, fmt.Errorf("port %d is not available (may be used by another application)", pm.LocalPort)
	}
	testListener.Close()

	if a.tokenSource == nil {
		return nil, fmt.Errorf("not authenticated")
	}

	tunnelID := fmt.Sprintf("%s-%s-%s-%d", conn.ProjectID, conn.InstanceName, conn.Zone, time.Now().UnixNano())

	tunnel := &Tunnel{
		ID:         tunnelID,
		ProjectID:  conn.ProjectID,
		VMName:     conn.InstanceName,
		Zone:       conn.Zone,
		LocalPort:  pm.LocalPort,
		RemotePort: pm.RemotePort,
		MappingID:  pm.ID,
		Label:      pm.Label,
		Status:     "starting",
		StartedAt:  time.Now(),
		Logs:       []string{},
		Cancel:     nil,
	}

	ctx, cancel := context.WithCancel(context.Background())
	tunnel.Cancel = cancel

	a.tunnelsMu.Lock()
	a.tunnels[tunnelID] = tunnel
	a.tunnelsMu.Unlock()

	ts := &a.tokenSource
	go iaptunnel.RunListener(ctx, tunnel, ts)

	return tunnel.ToInfo(), nil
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

func (a *App) getRunningTunnelPortFor(projectID, vmName, zone string, remotePort int) int {
	a.tunnelsMu.RLock()
	defer a.tunnelsMu.RUnlock()

	for _, t := range a.tunnels {
		if t.ProjectID == projectID && t.VMName == vmName && t.Zone == zone && t.RemotePort == remotePort && t.Status == "running" {
			return t.LocalPort
		}
	}
	return 0
}

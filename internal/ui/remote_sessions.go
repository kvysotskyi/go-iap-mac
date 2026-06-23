package ui

import (
	"fmt"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
	"github.com/kvysotskyi/go-iap/internal/session"
)

func (a *App) LaunchFreeRDP(connectionID string) error {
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
		return fmt.Errorf("connection not found")
	}

	if conn.Platform == "linux" {
		return fmt.Errorf("FreeRDP applies to Windows connections only")
	}

	localPort := a.getRunningTunnelPortFor(conn.ProjectID, conn.InstanceName, conn.Zone, 3389)
	password, _ := a.GetPasswordFromKeychain(conn.ProjectID, conn.Zone, conn.InstanceName, conn.Username)

	a.tunnelsMu.RLock()
	var targetTunnel *Tunnel
	for _, t := range a.tunnels {
		if t.ProjectID == conn.ProjectID && t.VMName == conn.InstanceName && t.Zone == conn.Zone && t.RemotePort == 3389 && t.Status == "running" {
			targetTunnel = t
			break
		}
	}
	a.tunnelsMu.RUnlock()

	screenW := 2560
	screenH := 1440
	scale := 0.85
	sz, err := ScaleWH(screenW, screenH, scale)
	if err != nil {
		return fmt.Errorf("failed to scale window size: %v", err)
	}

	tk, err := session.NewToolkit(conn.Platform)
	if err != nil {
		return err
	}

	var onLog func(string)
	if targetTunnel != nil {
		onLog = targetTunnel.AddLog
	}

	inp := session.PostTunnelInput{
		ConnectionID: connectionID,
		ProjectID:    conn.ProjectID,
		InstanceName: conn.InstanceName,
		Zone:         conn.Zone,
		Username:     conn.Username,
		LocalPort:    localPort,
		RDPPassword:  password,
		FreeRDPW:     sz.W,
		FreeRDPH:     sz.H,
		OnFreeRDPLog: onLog,
	}
	return tk.PostTunnel().Open(inp)
}

func (a *App) GetSSHCommand(connectionID string) (string, error) {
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
		return "", fmt.Errorf("connection not found")
	}
	if conn.Platform != "linux" {
		return "", fmt.Errorf("SSH applies to Linux connections only")
	}
	localPort := a.getRunningTunnelPortFor(conn.ProjectID, conn.InstanceName, conn.Zone, 22)
	user := session.SSHConnectionUser(conn.Username)
	return session.SSHCommandLine(localPort, conn.SSHIdentityPath, user)
}

func (a *App) LaunchSSHInTerminal(connectionID string) error {
	conn, err := a.getFavoriteByID(connectionID)
	if err != nil {
		return err
	}
	if conn.Platform != "linux" {
		return fmt.Errorf("SSH applies to Linux connections only")
	}
	localPort := a.getRunningTunnelPortFor(conn.ProjectID, conn.InstanceName, conn.Zone, 22)
	tk, err := session.NewToolkit(conn.Platform)
	if err != nil {
		return err
	}
	inp := session.PostTunnelInput{
		ConnectionID:    connectionID,
		ProjectID:       conn.ProjectID,
		InstanceName:    conn.InstanceName,
		Zone:            conn.Zone,
		Username:        conn.Username,
		SSHIdentityPath: conn.SSHIdentityPath,
		LocalPort:       localPort,
	}
	return tk.PostTunnel().Open(inp)
}

func (a *App) CheckFreeRDP() FreeRDPStatus {
	if p, ok := session.FreeRDPInstalled(); ok {
		return FreeRDPStatus{Installed: true, Path: p}
	}
	return FreeRDPStatus{Installed: false}
}

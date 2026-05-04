package ui

import (
	"context"
	"sync"
	"time"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
)

func (a *App) initConfigPath() {
	p, err := appconfig.DefaultPath(AppName, ConfigFileName)
	if err != nil {
		return
	}
	a.configPath = p
}

func (a *App) getConfigDir() string {
	return appconfig.Dir(a.configPath)
}

func (a *App) loadConfig() error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	cfg, err := appconfig.Load(a.configPath)
	if err != nil {
		return err
	}
	a.config = cfg
	return nil
}

func (a *App) saveConfig() error {
	a.configMu.RLock()
	cfg := a.config
	a.configMu.RUnlock()

	return appconfig.Write(a.configPath, cfg)
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.loadConfig()
	a.initCredentials()
}

func (a *App) Shutdown(ctx context.Context) {
	shutdownTimeout := 5 * time.Second
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var wg sync.WaitGroup

	a.tunnelsMu.Lock()
	for id, t := range a.tunnels {
		if t.Status == "running" || t.Status == "starting" {
			wg.Add(1)
			go func(tunnel *Tunnel, tunnelID string) {
				defer wg.Done()
				a.stopTunnelInternal(tunnel)
			}(t, id)
		}
	}
	a.tunnelsMu.Unlock()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-shutdownCtx.Done():
		a.tunnelsMu.Lock()
		for _, t := range a.tunnels {
			if t.Listener != nil {
				t.Listener.Close()
			}
		}
		a.tunnelsMu.Unlock()
	}
}

func (a *App) stopTunnelInternal(tunnel *Tunnel) {
	if tunnel.Cancel != nil {
		tunnel.Cancel()
	}
	if tunnel.Listener != nil {
		tunnel.Listener.Close()
	}
	tunnel.Status = "stopped"
}

func (a *App) saveConfigLocked() error {
	return appconfig.Write(a.configPath, a.config)
}

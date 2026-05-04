package session

import "fmt"

// NormalizePlatform maps persisted Favorite.Platform to a stable kind for the factory.
func NormalizePlatform(p string) string {
	if p == "linux" {
		return "linux"
	}
	return "windows"
}

// Toolkit is the abstract factory product: a bundle of strategies for one connection platform.
type Toolkit struct {
	postTunnel PostTunnelLauncher
}

// PostTunnel returns the strategy used after a tunnel is listening on LocalPort.
func (t Toolkit) PostTunnel() PostTunnelLauncher {
	return t.postTunnel
}

// NewToolkit selects implementations for the given platform string (e.g. Favorite.Platform).
func NewToolkit(platform string) (Toolkit, error) {
	switch NormalizePlatform(platform) {
	case "linux":
		return Toolkit{postTunnel: linuxSSHLauncher{}}, nil
	case "windows":
		return Toolkit{postTunnel: windowsFreeRDPLauncher{}}, nil
	default:
		return Toolkit{}, fmt.Errorf("unknown platform %q", platform)
	}
}

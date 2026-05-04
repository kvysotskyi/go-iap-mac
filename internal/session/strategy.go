package session

// PostTunnelLauncher is the strategy for opening a local remote client once the tunnel port is known.
type PostTunnelLauncher interface {
	Open(inp PostTunnelInput) error
}

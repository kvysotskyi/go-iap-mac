package session

// PostTunnelInput carries everything needed to open a client session after the IAP tunnel is up.
// It is intentionally free of *App / Wails types so launch logic stays testable and reusable.
type PostTunnelInput struct {
	ConnectionID string

	ProjectID    string
	InstanceName string
	Zone         string

	Username        string
	SSHIdentityPath string
	LocalPort       int

	// Windows / FreeRDP
	RDPPassword string
	RDPUserSpec string
	FreeRDPW    int
	FreeRDPH    int
	OnFreeRDPLog func(line string)
}

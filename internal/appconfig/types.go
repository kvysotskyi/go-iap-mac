package appconfig

// PortMapping is one local→remote port forward within a saved connection.
type PortMapping struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	RemotePort int    `json:"remotePort"`
	LocalPort  int    `json:"localPort"`
	IsDefault  bool   `json:"isDefault"`
}

// Config is the persisted application configuration (config.json root).
type Config struct {
	LastConnection *LastConnection `json:"lastConnection,omitempty"`
	Favorites      []Favorite      `json:"favorites"`
}

// LastConnection represents the last used connection settings.
type LastConnection struct {
	ProjectID          string `json:"projectId"`
	ProjectName        string `json:"projectName,omitempty"`
	InstanceName       string `json:"instanceName"`
	Zone               string `json:"zone"`
	RemotePort         int    `json:"remotePort"`
	PreferredLocalPort int    `json:"preferredLocalPort,omitempty"`
}

// Favorite represents a saved connection.
type Favorite struct {
	ID               string        `json:"id"`
	DisplayName      string        `json:"displayName"`
	ProjectID        string        `json:"projectId"`
	ProjectName      string        `json:"projectName,omitempty"`
	InstanceName     string        `json:"instanceName"`
	Zone             string        `json:"zone"`
	PortMappings     []PortMapping `json:"portMappings,omitempty"`
	CreatedAt        string        `json:"createdAt"`
	Platform         string        `json:"platform,omitempty"`
	Username         string        `json:"username,omitempty"`
	SSHIdentityPath  string        `json:"sshIdentityPath,omitempty"`
	Tags             []string      `json:"tags,omitempty"`
	HasBookmark      bool          `json:"hasBookmark"`
	BookmarkHasCreds bool          `json:"bookmarkHasCreds"`

	// Deprecated: migrated to PortMappings on load. Kept for JSON round-trip during migration.
	RemotePort int `json:"remotePort,omitempty"`
	LocalPort  int `json:"localPort,omitempty"`
}

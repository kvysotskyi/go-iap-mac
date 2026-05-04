package gcessh

// OperationResult is returned after installing or generating SSH keys (JSON shape matches the former main.SSHKeyOperationResult).
type OperationResult struct {
	Success        bool   `json:"success"`
	Error          string `json:"error,omitempty"`
	LinuxUsername  string `json:"linuxUsername,omitempty"`
	PublicKeyLine  string `json:"publicKeyLine,omitempty"`
	PrivateKeyPath string `json:"privateKeyPath,omitempty"`
	PublicKeyPath  string `json:"publicKeyPath,omitempty"`
}

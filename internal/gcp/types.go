package gcp

// Project is a GCP project row for the UI.
type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// VM is a Compute Engine instance row for the UI.
type VM struct {
	Name        string `json:"name"`
	Zone        string `json:"zone"`
	Status      string `json:"status"`
	PrivateIP   string `json:"privateIp"`
	MachineType string `json:"machineType"`
	IsWindows   bool   `json:"isWindows"`
}

// GcloudInfo describes a local gcloud CLI installation.
type GcloudInfo struct {
	Found   bool   `json:"found"`
	Path    string `json:"path,omitempty"`
	Version string `json:"version,omitempty"`
	Error   string `json:"error,omitempty"`
}

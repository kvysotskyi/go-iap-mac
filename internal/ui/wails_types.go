package ui

// AuthStatus represents the authentication status
type AuthStatus struct {
	Authenticated bool   `json:"authenticated"`
	Error         string `json:"error,omitempty"`
	Email         string `json:"email,omitempty"`
}

// AuthProgress represents progress during authentication
type AuthProgress struct {
	Status  string `json:"status"` // "starting", "running", "success", "error"
	Message string `json:"message"`
}

// WindowsAppStatus represents the Windows App availability status
type WindowsAppStatus struct {
	Installed bool   `json:"installed"`
	Path      string `json:"path,omitempty"`
	Error     string `json:"error,omitempty"`
}

// FreeRDPStatus represents the FreeRDP availability status
type FreeRDPStatus struct {
	Installed bool   `json:"installed"`
	Path      string `json:"path,omitempty"`
}

// BookmarkResult represents the result of a bookmark operation
type BookmarkResult struct {
	Success    bool   `json:"success"`
	BookmarkID string `json:"bookmarkId,omitempty"`
	Error      string `json:"error,omitempty"`
}

// WindowsPasswordRequest represents a request to generate/rotate Windows password
type WindowsPasswordRequest struct {
	ConnectionID   string `json:"connectionId"`
	Username       string `json:"username"`
	SaveToKeychain bool   `json:"saveToKeychain"`
	UpdateBookmark bool   `json:"updateBookmark"`
}

// WindowsPasswordResult represents the result of password generation
type WindowsPasswordResult struct {
	Success         bool   `json:"success"`
	Username        string `json:"username,omitempty"`
	Password        string `json:"password,omitempty"`
	Error           string `json:"error,omitempty"`
	BookmarkUpdated bool   `json:"bookmarkUpdated"`
	KeychainSaved   bool   `json:"keychainSaved"`
}

// Size is used for FreeRDP window sizing.
type Size struct {
	W int
	H int
}

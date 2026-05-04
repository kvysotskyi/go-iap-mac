package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
)

func (a *App) GetLastConnection() *appconfig.LastConnection {
	a.configMu.RLock()
	defer a.configMu.RUnlock()

	if a.config == nil || a.config.LastConnection == nil {
		return nil
	}
	lc := *a.config.LastConnection
	return &lc
}

func (a *App) SaveLastConnection(projectID, projectName, instanceName, zone string, remotePort, preferredLocalPort int) error {
	a.configMu.Lock()
	if a.config == nil {
		a.config = &appconfig.Config{Favorites: []appconfig.Favorite{}}
	}
	a.config.LastConnection = &appconfig.LastConnection{
		ProjectID:          projectID,
		ProjectName:        projectName,
		InstanceName:       instanceName,
		Zone:               zone,
		RemotePort:         remotePort,
		PreferredLocalPort: preferredLocalPort,
	}
	a.configMu.Unlock()

	return a.saveConfig()
}

func (a *App) GetFavorites() []appconfig.Favorite {
	a.configMu.RLock()
	defer a.configMu.RUnlock()

	if a.config == nil || a.config.Favorites == nil {
		return []appconfig.Favorite{}
	}

	favorites := make([]appconfig.Favorite, len(a.config.Favorites))
	copy(favorites, a.config.Favorites)
	return favorites
}

func (a *App) AddFavorite(displayName, projectID, projectName, instanceName, zone string, remotePort, preferredLocalPort int, platform, username string) (*appconfig.Favorite, error) {
	if platform != "linux" && platform != "windows" {
		platform = "windows"
	}
	username = strings.TrimSpace(username)
	localPort, err := a.GetFreePort()
	if err != nil {
		return nil, fmt.Errorf("failed to allocate local port: %w", err)
	}

	a.configMu.Lock()
	defer a.configMu.Unlock()

	if a.config == nil {
		a.config = &appconfig.Config{Favorites: []appconfig.Favorite{}}
	}

	for _, f := range a.config.Favorites {
		if f.ProjectID == projectID && f.InstanceName == instanceName && f.Zone == zone {
			return nil, fmt.Errorf("connection already exists for this VM")
		}
	}

	for _, f := range a.config.Favorites {
		if f.LocalPort == localPort {
			a.configMu.Unlock()
			localPort, err = a.GetFreePort()
			a.configMu.Lock()
			if err != nil {
				return nil, fmt.Errorf("failed to allocate local port: %w", err)
			}
		}
	}

	favoriteID := a.GenerateBookmarkID(projectID, instanceName, zone)

	favorite := appconfig.Favorite{
		ID:           favoriteID,
		DisplayName:  displayName,
		ProjectID:    projectID,
		ProjectName:  projectName,
		InstanceName: instanceName,
		Zone:         zone,
		RemotePort:   remotePort,
		LocalPort:    localPort,
		CreatedAt:    time.Now().Format(time.RFC3339),
		Platform:     platform,
		Username:     username,
	}

	a.config.Favorites = append(a.config.Favorites, favorite)

	a.configMu.Unlock()
	err = a.saveConfig()
	a.configMu.Lock()

	if err != nil {
		a.config.Favorites = a.config.Favorites[:len(a.config.Favorites)-1]
		return nil, fmt.Errorf("failed to save connection: %w", err)
	}

	return &favorite, nil
}

func (a *App) RemoveFavorite(favoriteID string) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	if a.config == nil || a.config.Favorites == nil {
		return fmt.Errorf("favorite not found")
	}

	found := false
	newFavorites := make([]appconfig.Favorite, 0, len(a.config.Favorites))
	for _, f := range a.config.Favorites {
		if f.ID == favoriteID {
			found = true
			continue
		}
		newFavorites = append(newFavorites, f)
	}

	if !found {
		return fmt.Errorf("favorite not found")
	}

	a.config.Favorites = newFavorites

	a.configMu.Unlock()
	err := a.saveConfig()
	a.configMu.Lock()

	return err
}

func (a *App) IsFavorite(projectID, instanceName, zone string) bool {
	a.configMu.RLock()
	defer a.configMu.RUnlock()

	if a.config == nil || a.config.Favorites == nil {
		return false
	}

	for _, f := range a.config.Favorites {
		if f.ProjectID == projectID && f.InstanceName == instanceName && f.Zone == zone {
			return true
		}
	}
	return false
}

func (a *App) GetFavoriteByVM(projectID, instanceName, zone string) *appconfig.Favorite {
	a.configMu.RLock()
	defer a.configMu.RUnlock()

	if a.config == nil || a.config.Favorites == nil {
		return nil
	}

	for _, f := range a.config.Favorites {
		if f.ProjectID == projectID && f.InstanceName == instanceName && f.Zone == zone {
			fav := f
			return &fav
		}
	}
	return nil
}

func (a *App) UpdateFavorite(favoriteID, displayName string, remotePort int) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	if a.config == nil || a.config.Favorites == nil {
		return fmt.Errorf("favorite not found")
	}

	found := false
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == favoriteID {
			if displayName != "" {
				a.config.Favorites[i].DisplayName = displayName
			}
			if remotePort > 0 {
				a.config.Favorites[i].RemotePort = remotePort
			}
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("favorite not found")
	}

	a.configMu.Unlock()
	err := a.saveConfig()
	a.configMu.Lock()

	return err
}

func (a *App) SetConnectionUsername(connectionID, username string) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	if a.config == nil || a.config.Favorites == nil {
		return fmt.Errorf("favorite not found")
	}

	username = strings.TrimSpace(username)
	found := false
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			a.config.Favorites[i].Username = username
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("favorite not found")
	}

	a.configMu.Unlock()
	err := a.saveConfig()
	a.configMu.Lock()

	return err
}

func (a *App) SetConnectionSSHIdentity(connectionID, identityPath string) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	if a.config == nil || a.config.Favorites == nil {
		return fmt.Errorf("favorite not found")
	}

	identityPath = strings.TrimSpace(identityPath)
	found := false
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			if a.config.Favorites[i].Platform != "linux" {
				return fmt.Errorf("SSH identity applies to Linux connections only")
			}
			a.config.Favorites[i].SSHIdentityPath = identityPath
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("favorite not found")
	}

	a.configMu.Unlock()
	err := a.saveConfig()
	a.configMu.Lock()

	return err
}

func (a *App) GetConnectionInfo(connectionID string) *appconfig.Favorite {
	a.configMu.RLock()
	defer a.configMu.RUnlock()

	for _, f := range a.config.Favorites {
		if f.ID == connectionID {
			copy := f
			return &copy
		}
	}
	return nil
}

func (a *App) UpdateConnectionBookmarkStatus(connectionID string, hasBookmark, hasCreds bool) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			a.config.Favorites[i].HasBookmark = hasBookmark
			a.config.Favorites[i].BookmarkHasCreds = hasCreds
			return a.saveConfigLocked()
		}
	}
	return fmt.Errorf("connection not found")
}

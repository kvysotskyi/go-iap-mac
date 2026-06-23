package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
	"github.com/kvysotskyi/go-iap/internal/iaptunnel"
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
	localPort, err := a.pickPortForMapping()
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

	favoriteID := a.GenerateBookmarkID(projectID, instanceName, zone)
	label := appconfig.DefaultMappingLabel(remotePort)

	favorite := appconfig.Favorite{
		ID:          favoriteID,
		DisplayName: displayName,
		ProjectID:   projectID,
		ProjectName: projectName,
		InstanceName: instanceName,
		Zone:        zone,
		PortMappings: []appconfig.PortMapping{{
			ID:         "default",
			Label:      label,
			RemotePort: remotePort,
			LocalPort:  localPort,
			IsDefault:  true,
		}},
		CreatedAt: time.Now().Format(time.RFC3339),
		Platform:  platform,
		Username:  username,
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

func (a *App) AddPortMapping(connectionID, label string, remotePort int) (*appconfig.PortMapping, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		label = appconfig.DefaultMappingLabel(remotePort)
	}
	if remotePort <= 0 || remotePort > 65535 {
		return nil, fmt.Errorf("invalid remote port: %d", remotePort)
	}

	localPort, err := a.pickPortForMapping()
	if err != nil {
		return nil, fmt.Errorf("failed to allocate local port: %w", err)
	}

	mappingID := fmt.Sprintf("mapping-%d", time.Now().UnixNano())
	mapping := appconfig.PortMapping{
		ID:         mappingID,
		Label:      label,
		RemotePort: remotePort,
		LocalPort:  localPort,
		IsDefault:  false,
	}

	a.configMu.Lock()
	defer a.configMu.Unlock()

	found := false
	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			a.config.Favorites[i].PortMappings = append(a.config.Favorites[i].PortMappings, mapping)
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("connection not found")
	}

	a.configMu.Unlock()
	err = a.saveConfig()
	a.configMu.Lock()

	if err != nil {
		// Roll back
		for i := range a.config.Favorites {
			if a.config.Favorites[i].ID == connectionID {
				pms := a.config.Favorites[i].PortMappings
				a.config.Favorites[i].PortMappings = pms[:len(pms)-1]
				break
			}
		}
		return nil, fmt.Errorf("failed to save: %w", err)
	}

	return &mapping, nil
}

func (a *App) RemovePortMapping(connectionID, mappingID string) error {
	a.configMu.Lock()
	defer a.configMu.Unlock()

	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID != connectionID {
			continue
		}
		pms := a.config.Favorites[i].PortMappings
		for j, pm := range pms {
			if pm.ID != mappingID {
				continue
			}
			if pm.IsDefault {
				return fmt.Errorf("cannot remove the default tunnel")
			}
			a.config.Favorites[i].PortMappings = append(pms[:j], pms[j+1:]...)
			a.configMu.Unlock()
			err := a.saveConfig()
			a.configMu.Lock()
			return err
		}
		return fmt.Errorf("port mapping not found")
	}
	return fmt.Errorf("connection not found")
}

// isMappingPortUsed returns true if localPort appears in any saved PortMapping
// (used when allocating ports for new mappings, called under configMu).
func isMappingPortUsed(c *appconfig.Config, port int) bool {
	for _, f := range c.Favorites {
		for _, pm := range f.PortMappings {
			if pm.LocalPort == port {
				return true
			}
		}
	}
	return false
}

// pickPortForMapping allocates a free local port not already used by any saved mapping.
// Must NOT be called while holding configMu (GetFreePort needs tunnelsMu read lock only).
func (a *App) pickPortForMapping() (int, error) {
	return iaptunnel.PickEphemeralLocalPort(func(port int) bool {
		if a.isPortInUse(port) {
			return false
		}
		a.configMu.RLock()
		defer a.configMu.RUnlock()
		return !isMappingPortUsed(a.config, port)
	})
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

// GetTags returns all unique tags used across saved connections, sorted.
func (a *App) GetTags() []string {
	a.configMu.RLock()
	defer a.configMu.RUnlock()

	seen := make(map[string]struct{})
	for _, f := range a.config.Favorites {
		for _, t := range f.Tags {
			if t = strings.TrimSpace(t); t != "" {
				seen[t] = struct{}{}
			}
		}
	}
	tags := make([]string, 0, len(seen))
	for t := range seen {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	return tags
}

// SetConnectionTags replaces the tag list for a connection.
func (a *App) SetConnectionTags(connectionID string, tags []string) error {
	clean := make([]string, 0, len(tags))
	seen := make(map[string]struct{})
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		clean = append(clean, t)
	}

	a.configMu.Lock()
	defer a.configMu.Unlock()

	for i := range a.config.Favorites {
		if a.config.Favorites[i].ID == connectionID {
			a.config.Favorites[i].Tags = clean
			return a.saveConfigLocked()
		}
	}
	return fmt.Errorf("connection not found")
}

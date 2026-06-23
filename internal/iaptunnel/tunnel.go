package iaptunnel

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"
)

// Tunnel is one active IAP TCP forward listener.
type Tunnel struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"projectId"`
	VMName     string    `json:"vmName"`
	Zone       string    `json:"zone"`
	LocalPort  int       `json:"localPort"`
	RemotePort int       `json:"remotePort"`
	MappingID  string    `json:"mappingId,omitempty"`
	Label      string    `json:"label,omitempty"`
	Status     string    `json:"status"`
	StartedAt  time.Time `json:"startedAt"`
	Logs       []string  `json:"logs"`
	BookmarkID string    `json:"bookmarkId,omitempty"`

	Listener net.Listener       `json:"-"`
	Cancel   context.CancelFunc `json:"-"`

	logsMu sync.Mutex
}

// TunnelInfo is JSON-safe tunnel metadata for the UI.
type TunnelInfo struct {
	ID         string   `json:"id"`
	ProjectID  string   `json:"projectId"`
	VMName     string   `json:"vmName"`
	Zone       string   `json:"zone"`
	LocalPort  int      `json:"localPort"`
	RemotePort int      `json:"remotePort"`
	MappingID  string   `json:"mappingId,omitempty"`
	Label      string   `json:"label,omitempty"`
	Status     string   `json:"status"`
	StartedAt  string   `json:"startedAt"`
	Logs       []string `json:"logs"`
	BookmarkID string   `json:"bookmarkId,omitempty"`
}

// AddLog appends a timestamped log line (bounded).
func (t *Tunnel) AddLog(msg string) {
	t.logsMu.Lock()
	defer t.logsMu.Unlock()
	timestamp := time.Now().Format("15:04:05")
	t.Logs = append(t.Logs, fmt.Sprintf("[%s] %s", timestamp, msg))
	if len(t.Logs) > 100 {
		t.Logs = t.Logs[len(t.Logs)-100:]
	}
}

// ToInfo returns a snapshot safe to serialize to JSON.
func (t *Tunnel) ToInfo() *TunnelInfo {
	t.logsMu.Lock()
	defer t.logsMu.Unlock()
	logs := make([]string, len(t.Logs))
	copy(logs, t.Logs)
	return &TunnelInfo{
		ID:         t.ID,
		ProjectID:  t.ProjectID,
		VMName:     t.VMName,
		Zone:       t.Zone,
		LocalPort:  t.LocalPort,
		RemotePort: t.RemotePort,
		MappingID:  t.MappingID,
		Label:      t.Label,
		Status:     t.Status,
		StartedAt:  t.StartedAt.Format(time.RFC3339),
		Logs:       logs,
		BookmarkID: t.BookmarkID,
	}
}

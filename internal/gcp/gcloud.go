package gcp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const gcloudInstallHint = "gcloud CLI not found. Please install Google Cloud SDK from https://cloud.google.com/sdk/docs/install"

// FindGcloud locates the gcloud binary and verifies it runs.
func FindGcloud() GcloudInfo {
	paths := []string{
		"/usr/local/bin/gcloud",
		"/opt/homebrew/bin/gcloud",
		"/usr/bin/gcloud",
		"/snap/bin/gcloud",
	}
	if homeDir, err := os.UserHomeDir(); err == nil {
		paths = append(paths,
			filepath.Join(homeDir, "google-cloud-sdk", "bin", "gcloud"),
			filepath.Join(homeDir, ".local", "bin", "gcloud"),
		)
	}

	if gcloudPath, err := exec.LookPath("gcloud"); err == nil {
		return verifyGcloud(gcloudPath)
	}
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return verifyGcloud(path)
		}
	}
	return GcloudInfo{Found: false, Error: gcloudInstallHint}
}

func verifyGcloud(path string) GcloudInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "version", "--format=value(version)")
	output, err := cmd.Output()
	if err != nil {
		return GcloudInfo{
			Found: true,
			Path:  path,
			Error: fmt.Sprintf("gcloud found but failed to get version: %v", err),
		}
	}
	return GcloudInfo{
		Found:   true,
		Path:    path,
		Version: strings.TrimSpace(string(output)),
	}
}

// ActiveAccount returns the gcloud account marked ACTIVE from `gcloud auth list`, or empty string on failure.
func ActiveAccount(gcloudPath string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, gcloudPath, "auth", "list", "--filter=status:ACTIVE", "--format=value(account)")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		s := strings.TrimSpace(line)
		if s != "" {
			return s
		}
	}
	return ""
}

// ApplicationDefaultLogin runs `gcloud auth application-default login` (browser OAuth).
func ApplicationDefaultLogin(ctx context.Context, gcloudPath string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, gcloudPath, "auth", "application-default", "login")
	return cmd.CombinedOutput()
}

// ApplicationDefaultRevoke runs `gcloud auth application-default revoke`.
func ApplicationDefaultRevoke(ctx context.Context, gcloudPath string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, gcloudPath, "auth", "application-default", "revoke")
	return cmd.CombinedOutput()
}

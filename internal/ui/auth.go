package ui

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/kvysotskyi/go-iap/internal/gcp"
)

func (a *App) initCredentials() error {
	ctx := context.Background()
	tokenSource, err := gcp.ApplicationDefaultTokenSource(ctx)
	if err != nil {
		return fmt.Errorf("failed to get default credentials: %w", err)
	}
	a.tokenSource = tokenSource
	return nil
}

func (a *App) CheckAuth() AuthStatus {
	if a.tokenSource == nil {
		if err := a.initCredentials(); err != nil {
			return AuthStatus{
				Authenticated: false,
				Error:         "Application Default Credentials not found. Please run 'gcloud auth application-default login' to authenticate.",
			}
		}
	}

	token, err := a.tokenSource.Token()
	if err != nil {
		return AuthStatus{
			Authenticated: false,
			Error:         fmt.Sprintf("Failed to get token: %v. Please run 'gcloud auth application-default login'", err),
		}
	}

	if !token.Valid() {
		return AuthStatus{
			Authenticated: false,
			Error:         "Token is invalid or expired. Please run 'gcloud auth application-default login'",
		}
	}

	st := AuthStatus{Authenticated: true}
	if g := gcp.FindGcloud(); g.Found && g.Path != "" {
		st.Email = gcp.ActiveAccount(g.Path)
	}
	return st
}

func (a *App) FindGcloud() GcloudInfo {
	return gcp.FindGcloud()
}

func (a *App) OpenGcloudInstallPage() error {
	return exec.Command("open", "https://cloud.google.com/sdk/docs/install").Run()
}

func (a *App) RunADCLogin() AuthProgress {
	gcloudInfo := gcp.FindGcloud()
	if !gcloudInfo.Found {
		return AuthProgress{
			Status:  "error",
			Message: gcloudInfo.Error,
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	output, err := gcp.ApplicationDefaultLogin(ctx, gcloudInfo.Path)
	outputStr := string(output)

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return AuthProgress{
				Status:  "error",
				Message: "Authentication timed out after 5 minutes",
			}
		}
		return AuthProgress{
			Status:  "error",
			Message: fmt.Sprintf("Authentication failed: %v\n%s", err, outputStr),
		}
	}

	a.tokenSource = nil

	if err := a.initCredentials(); err != nil {
		return AuthProgress{
			Status:  "error",
			Message: fmt.Sprintf("Credentials saved but failed to load: %v", err),
		}
	}

	authStatus := a.CheckAuth()
	if !authStatus.Authenticated {
		return AuthProgress{
			Status:  "error",
			Message: fmt.Sprintf("Authentication completed but verification failed: %s", authStatus.Error),
		}
	}

	return AuthProgress{
		Status:  "success",
		Message: "Successfully authenticated with Google Cloud",
	}
}

func (a *App) RunADCRevoke() AuthProgress {
	gcloudInfo := gcp.FindGcloud()
	if !gcloudInfo.Found {
		return AuthProgress{
			Status:  "error",
			Message: gcloudInfo.Error,
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	output, err := gcp.ApplicationDefaultRevoke(ctx, gcloudInfo.Path)
	a.tokenSource = nil

	if err != nil {
		return AuthProgress{
			Status:  "error",
			Message: fmt.Sprintf("gcloud auth application-default revoke failed: %v\n%s", err, strings.TrimSpace(string(output))),
		}
	}

	msg := strings.TrimSpace(string(output))
	if msg == "" {
		msg = "Application Default Credentials revoked"
	}
	return AuthProgress{
		Status:  "success",
		Message: msg,
	}
}

func (a *App) RefreshAuth() AuthStatus {
	a.tokenSource = nil
	return a.CheckAuth()
}

func (a *App) ListProjects(filter string) ([]Project, error) {
	if a.tokenSource == nil {
		return nil, fmt.Errorf("not authenticated")
	}
	return gcp.ListProjects(context.Background(), a.tokenSource, filter)
}

func (a *App) ListVMs(projectID, filter string) ([]VM, error) {
	if a.tokenSource == nil {
		return nil, fmt.Errorf("not authenticated")
	}
	return gcp.ListVMs(context.Background(), a.tokenSource, projectID, filter)
}

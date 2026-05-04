package gcp

import (
	"context"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// DefaultOAuthScopes are used for Application Default Credentials (same as the previous in-app defaults).
var DefaultOAuthScopes = []string{
	"https://www.googleapis.com/auth/cloud-platform",
	"https://www.googleapis.com/auth/compute.readonly",
}

// ApplicationDefaultTokenSource returns an ADC token source for Google Cloud APIs.
func ApplicationDefaultTokenSource(ctx context.Context) (oauth2.TokenSource, error) {
	return google.DefaultTokenSource(ctx, DefaultOAuthScopes...)
}

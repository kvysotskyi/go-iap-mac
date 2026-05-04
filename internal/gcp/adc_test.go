package gcp

import "testing"

func TestDefaultOAuthScopes(t *testing.T) {
	if len(DefaultOAuthScopes) < 2 {
		t.Fatalf("expected at least 2 scopes, got %v", DefaultOAuthScopes)
	}
}

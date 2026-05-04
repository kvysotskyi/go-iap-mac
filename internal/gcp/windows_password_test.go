package gcp

import "testing"

func TestNormalizeInstanceZone(t *testing.T) {
	if got := NormalizeInstanceZone("us-central1-a"); got != "us-central1-a" {
		t.Fatalf("short zone: %q", got)
	}
	if got := NormalizeInstanceZone("zones/us-central1-a"); got != "us-central1-a" {
		t.Fatalf("full path: %q", got)
	}
}

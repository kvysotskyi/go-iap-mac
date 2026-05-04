package gcessh

import (
	"testing"

	"google.golang.org/api/compute/v1"
)

func TestNormalizeLinuxUsername(t *testing.T) {
	if _, err := NormalizeLinuxUsername(""); err == nil {
		t.Fatal("expected error for empty")
	}
	u, err := NormalizeLinuxUsername("my-user_1")
	if err != nil || u != "my-user_1" {
		t.Fatalf("got %q %v", u, err)
	}
}

func TestMergeSSHKeysMetadata(t *testing.T) {
	meta := &compute.Metadata{Items: []*compute.MetadataItems{
		{Key: metadataSSHKeys, Value: strPtr("a:ssh-rsa AAA")},
	}}
	got := MergeSSHKeysMetadata(meta, "b", "ssh-ed25519 BBB")
	want := "a:ssh-rsa AAA\nb:ssh-ed25519 BBB"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestInstanceUsesOSLogin(t *testing.T) {
	if InstanceUsesOSLogin(nil) {
		t.Fatal("nil metadata")
	}
	meta := &compute.Metadata{Items: []*compute.MetadataItems{
		{Key: metadataOSLogin, Value: strPtr("TRUE")},
	}}
	if !InstanceUsesOSLogin(meta) {
		t.Fatal("expected true")
	}
}

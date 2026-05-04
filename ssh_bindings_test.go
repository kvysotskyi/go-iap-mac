package main

import (
	"reflect"
	"strings"
	"testing"
)

// Regression: Wails binds *App; these methods must appear on the pointer type (see *_GOOS.go naming in go help buildconstraint).
func TestAppSSHKeyMethodsForWailsBinding(t *testing.T) {
	ty := reflect.TypeOf((*App)(nil))
	for _, name := range []string{
		"InstallSSHPublicKeyOnInstance",
		"GenerateInstallSSHKeyPair",
	} {
		m, ok := ty.MethodByName(name)
		if !ok {
			var sshLike []string
			for i := 0; i < ty.NumMethod(); i++ {
				n := ty.Method(i).Name
				if strings.Contains(strings.ToLower(n), "ssh") {
					sshLike = append(sshLike, n)
				}
			}
			t.Fatalf("missing *App method %q (Wails will not expose it). SSH-like methods: %v", name, sshLike)
		}
		if !m.IsExported() {
			t.Fatalf("method %q must be exported for Wails", name)
		}
	}
}

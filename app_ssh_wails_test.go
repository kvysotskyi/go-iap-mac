package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kvysotskyi/go-iap/internal/ui"
)

// Wails binds exported methods on the app struct. This test stays in package main (small entry package)
// and imports internal/ui, which cannot import main.
func TestAppSSHKeyMethodsForWailsBinding(t *testing.T) {
	ty := reflect.TypeOf((*ui.App)(nil))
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
			t.Fatalf("missing *ui.App method %q (Wails will not expose it). SSH-like methods: %v", name, sshLike)
		}
		if !m.IsExported() {
			t.Fatalf("method %q must be exported for Wails", name)
		}
	}
}

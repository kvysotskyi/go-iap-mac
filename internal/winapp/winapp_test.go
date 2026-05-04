package winapp

import "testing"

func TestStableBookmarkIDDeterministic(t *testing.T) {
	a := StableBookmarkID("p", "vm", "z1")
	b := StableBookmarkID("p", "vm", "z1")
	if a != b || len(a) != 7 {
		t.Fatalf("got %q len=%d", a, len(a))
	}
}

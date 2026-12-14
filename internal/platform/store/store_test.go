package store

import (
	"testing"
)

func TestValidAccountLabel(t *testing.T) {
	for _, ok := range []string{"default", "business", "shop-2", "a_b"} {
		if ValidAccountLabel(ok) != nil {
			t.Errorf("%q must be valid", ok)
		}
	}
	for _, bad := range []string{"", "Business", "-x", "a b", "x;drop"} {
		if ValidAccountLabel(bad) == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}

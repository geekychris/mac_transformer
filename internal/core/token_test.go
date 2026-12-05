package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreateToken(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "api-token")
	a, err := LoadOrCreateToken(p)
	if err != nil || len(a) < 32 {
		t.Fatalf("create: %q %v", a, err)
	}
	b, _ := LoadOrCreateToken(p)
	if a != b {
		t.Fatalf("token not stable: %q vs %q", a, b)
	}
	st, _ := osStat(p)
	if st&0o077 != 0 {
		t.Fatalf("mode %o too open", st)
	}
}

func osStat(p string) (uint32, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return 0, err
	}
	return uint32(fi.Mode().Perm()), nil
}

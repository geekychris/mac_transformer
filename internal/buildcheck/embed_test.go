package buildcheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestMainEmbedPatternsMatchFiles checks that every //go:embed pattern in
// main.go matches at least one file on a clean checkout. A pattern with no
// match (e.g. all:frontend/dist, which is gitignored build output) makes
// `go build ./...` fail with "pattern ...: no matching files found".
func TestMainEmbedPatternsMatchFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	src, err := os.ReadFile(filepath.Join(root, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^//go:embed\s+(.+)$`)
	matches := re.FindAllStringSubmatch(string(src), -1)
	if len(matches) == 0 {
		t.Fatal("no //go:embed directives found in main.go")
	}
	for _, m := range matches {
		for _, pat := range strings.Fields(m[1]) {
			pat = strings.TrimPrefix(pat, "all:")
			found := false
			// Glob/WalkDir errors are deliberately ignored: any failure leaves
			// found=false, which fails the test below.
			hits, _ := filepath.Glob(filepath.Join(root, pat))
			for _, h := range hits {
				fi, err := os.Stat(h)
				if err != nil {
					continue
				}
				if !fi.IsDir() {
					found = true
					break
				}
				_ = filepath.WalkDir(h, func(p string, d os.DirEntry, err error) error {
					if err == nil && !d.IsDir() {
						found = true
					}
					return nil
				})
				if found {
					break
				}
			}
			if !found {
				t.Errorf("go:embed pattern %q in main.go matches no files in a clean checkout", pat)
			}
		}
	}
}

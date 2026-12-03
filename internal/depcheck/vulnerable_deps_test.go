package depcheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// cmpSemver compares two semver strings (optional leading "v"), including
// prerelease parts such as Go pseudo-versions (0.58.1-0.2026...-abcdef).
func cmpSemver(a, b string) int {
	split := func(v string) ([]string, []string) {
		v = strings.TrimPrefix(v, "v")
		core, pre, _ := strings.Cut(v, "-")
		var p []string
		if pre != "" {
			p = strings.Split(pre, ".")
		}
		return strings.Split(core, "."), p
	}
	ac, ap := split(a)
	bc, bp := split(b)
	for i := 0; i < 3; i++ {
		x, _ := strconv.Atoi(ac[i])
		y, _ := strconv.Atoi(bc[i])
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	if len(ap) == 0 && len(bp) == 0 {
		return 0
	}
	if len(ap) == 0 {
		return 1
	}
	if len(bp) == 0 {
		return -1
	}
	for i := 0; i < len(ap) && i < len(bp); i++ {
		x, ex := strconv.Atoi(ap[i])
		y, ey := strconv.Atoi(bp[i])
		switch {
		case ex == nil && ey == nil && x != y:
			if x < y {
				return -1
			}
			return 1
		case ex == nil && ey != nil:
			return -1
		case ex != nil && ey == nil:
			return 1
		case ex != nil && ey != nil && ap[i] != bp[i]:
			if ap[i] < bp[i] {
				return -1
			}
			return 1
		}
	}
	return len(ap) - len(bp)
}

func TestGoModulesPatched(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	min := map[string]string{
		"golang.org/x/crypto": "0.58.1-0.20261009181718-2f1f834330b2",
		"golang.org/x/image":  "0.45.0",
		"golang.org/x/text":   "0.41.0",
	}
	for mod, want := range min {
		m := regexp.MustCompile(`(?m)^\s*(?:require\s+)?` + regexp.QuoteMeta(mod) + `\s+v(\S+)`).FindSubmatch(data)
		if m == nil {
			t.Errorf("%s not found in go.mod", mod)
			continue
		}
		if got := string(m[1]); cmpSemver(got, want) < 0 {
			t.Errorf("%s is %s in go.mod; need >= %s (known advisories)", mod, got, want)
		}
	}
}

func TestNpmPackagesPatched(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "frontend", "package-lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lock struct {
		Packages map[string]struct {
			Version string `json:"version"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		t.Fatal(err)
	}
	min := map[string]string{"vite": "8.2.4", "source-map-js": "1.2.2"}
	for pkg, want := range min {
		e, ok := lock.Packages["node_modules/"+pkg]
		if !ok {
			t.Errorf("%s not in package-lock.json", pkg)
			continue
		}
		if cmpSemver(e.Version, want) < 0 {
			t.Errorf("%s is %s in package-lock.json; need >= %s (known advisories)", pkg, e.Version, want)
		}
	}
}

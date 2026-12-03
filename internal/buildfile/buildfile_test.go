package buildfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestCloudstackBuildFile asserts the repository root has a cloudstack.build.yaml
// that Jenkins pr-check can run headless: it must name a stack and give
// setup, build, test and verify commands, and must build the frontend first
// (main.go embeds frontend/dist).
func TestCloudstackBuildFile(t *testing.T) {
	path := filepath.Join("..", "..", "cloudstack.build.yaml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("repository root has no cloudstack.build.yaml, so Jenkins pr-check falls back to the Go default and fails")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read cloudstack.build.yaml: %v", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("invalid YAML: %v", err)
	}
	if s, _ := doc["stack"].(string); s == "" {
		t.Errorf("stack not named")
	}
	for _, k := range []string{"setup", "build", "test", "verify"} {
		if v, ok := doc[k]; !ok || v == nil {
			t.Errorf("no %q commands", k)
		}
	}
	if !strings.Contains(string(data), "npm") {
		t.Errorf("frontend (npm) build not part of the build file")
	}
}

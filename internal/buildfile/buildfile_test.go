package buildfile

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// buildFile mirrors the schema cws accepts: a stack plus a commands map of
// single shell strings. Unknown fields are rejected (KnownFields) the way cws
// rejects them, so a list-of-steps layout fails here too.
type buildFile struct {
	Stack    string            `yaml:"stack"`
	Commands map[string]string `yaml:"commands"`
}

func load(t *testing.T, data []byte) (buildFile, error) {
	t.Helper()
	var bf buildFile
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	err := dec.Decode(&bf)
	return bf, err
}

func TestCloudstackBuildFile(t *testing.T) {
	path := filepath.Join("..", "..", "cloudstack.build.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read cloudstack.build.yaml: %v", err)
	}
	bf, err := load(t, data)
	if err != nil {
		t.Fatalf("cloudstack.build.yaml does not match the cws schema: %v", err)
	}
	if bf.Stack != "go-service" {
		t.Errorf("stack = %q, want go-service", bf.Stack)
	}
	for _, k := range []string{"setup", "build", "test", "verify"} {
		if strings.TrimSpace(bf.Commands[k]) == "" {
			t.Errorf("commands.%s missing or empty", k)
		}
	}
	if !strings.Contains(bf.Commands["setup"], "npm ci") {
		t.Errorf("setup must install frontend deps (npm ci)")
	}
	v := bf.Commands["verify"]
	for _, want := range []string{"go vet", "gofmt", "go test", "npm run build"} {
		if !strings.Contains(v, want) {
			t.Errorf("verify lacks %q", want)
		}
	}
	for k, c := range bf.Commands {
		if !strings.Contains(c, "set -e") {
			t.Errorf("commands.%s has several steps but no set -e", k)
		}
	}
}

func TestLoadRejectsStepLists(t *testing.T) {
	bad := []byte("stack: go\nsetup:\n  - echo hi\n")
	if _, err := load(t, bad); err == nil {
		t.Fatal("top-level setup list was accepted; it must be rejected")
	}
	bad = []byte("stack: go\ncommands:\n  verify:\n    - go test\n")
	if _, err := load(t, bad); err == nil {
		t.Fatal("commands as list was accepted; it must be rejected")
	}
}

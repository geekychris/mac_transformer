package core

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TokenEnv lets a caller (e.g. the mt CLI on another shell) supply the API
// token explicitly instead of reading the token file.
const TokenEnv = "MAC_TRANSFORMER_TOKEN"

// TokenPath is where the per-install API token lives (mode 0600).
func TokenPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".mac-transformer", "api-token")
}

// LoadOrCreateToken returns the token stored at path, generating a fresh
// 256-bit random one (file mode 0600, dir 0700) if none exists yet.
func LoadOrCreateToken(path string) (string, error) {
	if b, err := os.ReadFile(path); err == nil {
		if t := strings.TrimSpace(string(b)); t != "" {
			_ = os.Chmod(path, 0o600)
			return t, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("read api token: %w", err)
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate api token: %w", err)
	}
	tok := hex.EncodeToString(buf)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("create api token dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(tok+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("write api token: %w", err)
	}
	return tok, nil
}

// ReadToken returns the token from TokenEnv or the token file, without
// creating one (clients should not mint tokens the server doesn't know).
func ReadToken() (string, error) {
	if t := strings.TrimSpace(os.Getenv(TokenEnv)); t != "" {
		return t, nil
	}
	b, err := os.ReadFile(TokenPath())
	if err != nil {
		return "", fmt.Errorf("read api token (is the app running?): %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}

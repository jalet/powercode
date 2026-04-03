package secret

import (
	"fmt"
	"os"
)

// MountPath is the container path where the API key secret is mounted.
const MountPath = "/run/secrets/anthropic_api_key"

// Mount writes apiKey to a temp file (chmod 0600) and appends the volume
// mount and env var args to args. Returns a cleanup function that removes
// the temp file. If apiKey is empty, cleanup is a no-op and args is unchanged.
func Mount(apiKey string, args *[]string) (cleanup func(), err error) {
	if apiKey == "" {
		return func() {}, nil
	}

	f, err := os.CreateTemp("", "powercode-secret-*")
	if err != nil {
		return func() {}, fmt.Errorf("creating secret temp file: %w", err)
	}

	if err := os.Chmod(f.Name(), 0600); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return func() {}, err
	}

	if _, err := f.WriteString(apiKey); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return func() {}, err
	}
	_ = f.Close()

	*args = append(*args, "-v", fmt.Sprintf("%s:%s:ro", f.Name(), MountPath))
	*args = append(*args, "-e", fmt.Sprintf("POWERCODE_SECRET_FILE=%s", MountPath))

	return func() { _ = os.Remove(f.Name()) }, nil
}

// ResolveAPIKey returns the API key using this priority:
// 1. flagKey (if non-empty)
// 2. os.Getenv(apiKeyEnv) (if apiKeyEnv non-empty)
// 3. os.Getenv("ANTHROPIC_API_KEY")
// Empty string is valid (interactive login flow).
func ResolveAPIKey(apiKeyEnv, flagKey string) string {
	if flagKey != "" {
		return flagKey
	}
	if apiKeyEnv != "" {
		if v := os.Getenv(apiKeyEnv); v != "" {
			return v
		}
	}
	return os.Getenv("ANTHROPIC_API_KEY")
}

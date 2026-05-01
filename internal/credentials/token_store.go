package credentials

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const keychainService = "Katha"

// Legacy Keychain account for GitHub — preserved for existing installs.
const keychainAccountGitHub = "github_pat"

// TokenStore persists PATs in Keychain (macOS) or a restricted file fallback.
type TokenStore struct {
	baseConfigDir string
}

// NewGitHubTokenStore builds the default credential store (GitHub + generic sources).
func NewGitHubTokenStore(baseConfigDir string) *TokenStore {
	return &TokenStore{baseConfigDir: baseConfigDir}
}

func keychainAccountForProvider(provider string) string {
	p := strings.ToLower(strings.TrimSpace(provider))
	if p == "github" {
		return keychainAccountGitHub
	}
	return "katha_" + p + "_pat"
}

func (s *TokenStore) fallbackPath(provider string) string {
	p := strings.ToLower(strings.TrimSpace(provider))
	if p == "" {
		p = "unknown"
	}
	return filepath.Join(s.baseConfigDir, "Katha", p+".token")
}

// SaveGitHubToken stores the GitHub PAT under the legacy keychain account.
func (s *TokenStore) SaveGitHubToken(ctx context.Context, token string) error {
	return s.SaveSourceToken(ctx, "github", token)
}

// GetGitHubToken loads the GitHub PAT.
func (s *TokenStore) GetGitHubToken(ctx context.Context) (string, error) {
	return s.GetSourceToken(ctx, "github")
}

// DeleteGitHubToken removes the GitHub PAT.
func (s *TokenStore) DeleteGitHubToken(ctx context.Context) error {
	return s.DeleteSourceToken(ctx, "github")
}

// SaveSourceToken stores a token for the given provider id (e.g. github, gitlab).
func (s *TokenStore) SaveSourceToken(ctx context.Context, provider string, token string) error {
	p := strings.ToLower(strings.TrimSpace(provider))
	if p == "" {
		return errors.New("empty provider")
	}
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return errors.New("empty token")
	}
	if runtime.GOOS == "darwin" {
		if err := s.saveToKeychain(ctx, keychainAccountForProvider(p), trimmed); err == nil {
			return nil
		}
	}
	return s.saveFallbackFile(p, trimmed)
}

// GetSourceToken reads a token for the provider.
func (s *TokenStore) GetSourceToken(ctx context.Context, provider string) (string, error) {
	p := strings.ToLower(strings.TrimSpace(provider))
	if p == "" {
		return "", errors.New("empty provider")
	}
	if runtime.GOOS == "darwin" {
		if token, err := s.getFromKeychain(ctx, keychainAccountForProvider(p)); err == nil && token != "" {
			return token, nil
		}
	}
	data, err := os.ReadFile(s.fallbackPath(p))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// DeleteSourceToken removes stored credentials for the provider.
func (s *TokenStore) DeleteSourceToken(ctx context.Context, provider string) error {
	p := strings.ToLower(strings.TrimSpace(provider))
	var firstErr error
	if runtime.GOOS == "darwin" {
		if err := s.deleteFromKeychain(ctx, keychainAccountForProvider(p)); err != nil {
			firstErr = err
		}
	}
	if err := os.Remove(s.fallbackPath(p)); err != nil && !errors.Is(err, os.ErrNotExist) && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func (s *TokenStore) saveFallbackFile(provider string, token string) error {
	path := s.fallbackPath(provider)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(token), 0o600)
}

func (s *TokenStore) saveToKeychain(ctx context.Context, account string, token string) error {
	deleteCmd := exec.CommandContext(ctx, "security", "delete-generic-password", "-s", keychainService, "-a", account)
	_ = deleteCmd.Run()
	cmd := exec.CommandContext(ctx, "security", "add-generic-password", "-U", "-s", keychainService, "-a", account, "-w", token)
	return cmd.Run()
}

func (s *TokenStore) getFromKeychain(ctx context.Context, account string) (string, error) {
	cmd := exec.CommandContext(ctx, "security", "find-generic-password", "-s", keychainService, "-a", account, "-w")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (s *TokenStore) deleteFromKeychain(ctx context.Context, account string) error {
	cmd := exec.CommandContext(ctx, "security", "delete-generic-password", "-s", keychainService, "-a", account)
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && strings.Contains(string(exitErr.Stderr), "could not be found") {
			return nil
		}
		return err
	}
	return nil
}

// GitHubTokenStore is a backward-compatible alias for TokenStore.
type GitHubTokenStore = TokenStore

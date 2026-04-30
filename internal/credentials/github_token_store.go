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

const (
	keychainService = "Katha"
	keychainAccount = "github_pat"
)

type GitHubTokenStore struct {
	fallbackPath string
}

func NewGitHubTokenStore(baseConfigDir string) *GitHubTokenStore {
	return &GitHubTokenStore{
		fallbackPath: filepath.Join(baseConfigDir, "Katha", "github.token"),
	}
}

func (s *GitHubTokenStore) SaveGitHubToken(ctx context.Context, token string) error {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return errors.New("empty github token")
	}
	if runtime.GOOS == "darwin" {
		if err := s.saveToKeychain(ctx, trimmed); err == nil {
			return nil
		}
		// TODO: remove fallback once all environments use Keychain reliably.
	}
	return s.saveFallback(trimmed)
}

func (s *GitHubTokenStore) GetGitHubToken(ctx context.Context) (string, error) {
	if runtime.GOOS == "darwin" {
		if token, err := s.getFromKeychain(ctx); err == nil && token != "" {
			return token, nil
		}
	}
	data, err := os.ReadFile(s.fallbackPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func (s *GitHubTokenStore) DeleteGitHubToken(ctx context.Context) error {
	var firstErr error
	if runtime.GOOS == "darwin" {
		if err := s.deleteFromKeychain(ctx); err != nil {
			firstErr = err
		}
	}
	if err := os.Remove(s.fallbackPath); err != nil && !errors.Is(err, os.ErrNotExist) && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func (s *GitHubTokenStore) saveFallback(token string) error {
	if err := os.MkdirAll(filepath.Dir(s.fallbackPath), 0o700); err != nil {
		return err
	}
	return os.WriteFile(s.fallbackPath, []byte(token), 0o600)
}

func (s *GitHubTokenStore) saveToKeychain(ctx context.Context, token string) error {
	deleteCmd := exec.CommandContext(ctx, "security", "delete-generic-password", "-s", keychainService, "-a", keychainAccount)
	_ = deleteCmd.Run()
	cmd := exec.CommandContext(ctx, "security", "add-generic-password", "-U", "-s", keychainService, "-a", keychainAccount, "-w", token)
	return cmd.Run()
}

func (s *GitHubTokenStore) getFromKeychain(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "security", "find-generic-password", "-s", keychainService, "-a", keychainAccount, "-w")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (s *GitHubTokenStore) deleteFromKeychain(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "security", "delete-generic-password", "-s", keychainService, "-a", keychainAccount)
	if err := cmd.Run(); err != nil {
		// It's fine if record does not exist.
		if exitErr, ok := err.(*exec.ExitError); ok && strings.Contains(string(exitErr.Stderr), "could not be found") {
			return nil
		}
		return err
	}
	return nil
}

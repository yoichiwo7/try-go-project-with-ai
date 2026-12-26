package ctl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type session struct {
	issuer   string
	clientID string
	audience string
}

func (s *session) oauthConfig(ctx context.Context) (*oauth2.Config, error) {
	provider, err := oidc.NewProvider(ctx, s.issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider: %w", err)
	}
	return &oauth2.Config{
		ClientID: s.clientID,
		Endpoint: provider.Endpoint(),
		Scopes: []string{
			oidc.ScopeOpenID, "email", "groups", oidc.ScopeOfflineAccess,
			// Dex adds this client ID to the audience of the token.
			"audience:server:client_id:" + s.audience,
		},
	}, nil
}

// login runs the OAuth 2.0 Device Authorization Grant (RFC 8628). The browser can
// be on another machine, so it also works over SSH and in cloud sessions.
func (s *session) login(ctx context.Context, out io.Writer) error {
	cfg, err := s.oauthConfig(ctx)
	if err != nil {
		return err
	}
	device, err := cfg.DeviceAuth(ctx)
	if err != nil {
		return fmt.Errorf("start device login: %w", err)
	}
	fmt.Fprintf(out, "Open %s and enter the code %s\n", device.VerificationURI, device.UserCode)
	token, err := cfg.DeviceAccessToken(ctx, device)
	if err != nil {
		return fmt.Errorf("complete device login: %w", err)
	}
	if err := saveToken(token); err != nil {
		return err
	}
	fmt.Fprintln(out, "Logged in.")
	return nil
}

// httpClient adds the saved access token to each request and refreshes it first
// when it has expired.
func (s *session) httpClient(ctx context.Context) (*http.Client, error) {
	saved, err := loadToken()
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("not logged in: run `employeectl login`")
	}
	if err != nil {
		return nil, err
	}
	if saved.Valid() {
		return oauth2.NewClient(ctx, oauth2.StaticTokenSource(saved)), nil
	}
	cfg, err := s.oauthConfig(ctx)
	if err != nil {
		return nil, err
	}
	fresh, err := cfg.TokenSource(ctx, saved).Token()
	if err != nil {
		return nil, fmt.Errorf("refresh token, run `employeectl login` again: %w", err)
	}
	// The identity provider rotates refresh tokens, so the old one is now useless.
	if err := saveToken(fresh); err != nil {
		return nil, err
	}
	return oauth2.NewClient(ctx, oauth2.StaticTokenSource(fresh)), nil
}

func tokenPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "employeectl", "token.json"), nil
}

func loadToken() (*oauth2.Token, error) {
	path, err := tokenPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // the path comes from the user's own configuration directory
	if err != nil {
		return nil, err
	}
	token := new(oauth2.Token)
	if err := json.Unmarshal(data, token); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return token, nil
}

func saveToken(token *oauth2.Token) error {
	path, err := tokenPath()
	if err != nil {
		return err
	}
	data, err := json.Marshal(token) //nolint:gosec // storing the token is the purpose, with mode 0600
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

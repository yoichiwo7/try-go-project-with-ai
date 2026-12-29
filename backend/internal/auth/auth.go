// Package auth verifies OIDC-issued JWT bearer tokens.
package auth

import (
	"context"
	"fmt"
	"slices"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Group names a set of users in the identity provider. Each API requires one.
type Group string

const (
	GroupHR    Group = "hr"
	GroupAdmin Group = "admin"
)

type Identity struct {
	Subject string
	Email   string
	groups  []string
}

func (i Identity) InGroup(g Group) bool {
	return slices.Contains(i.groups, string(g))
}

type Verifier struct {
	tokens *oidc.IDTokenVerifier
}

// NewVerifier discovers the issuer's signing keys. It accepts only tokens whose
// audience contains audience.
func NewVerifier(ctx context.Context, issuer, audience string) (*Verifier, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider: %w", err)
	}
	return &Verifier{tokens: provider.Verifier(&oidc.Config{ClientID: audience})}, nil
}

func (v *Verifier) Verify(ctx context.Context, rawToken string) (Identity, error) {
	token, err := v.tokens.Verify(ctx, rawToken)
	if err != nil {
		return Identity{}, err
	}
	var claims struct {
		Email  string   `json:"email"`
		Groups []string `json:"groups"`
	}
	if err := token.Claims(&claims); err != nil {
		return Identity{}, fmt.Errorf("parse claims: %w", err)
	}
	return Identity{Subject: token.Subject, Email: claims.Email, groups: claims.Groups}, nil
}

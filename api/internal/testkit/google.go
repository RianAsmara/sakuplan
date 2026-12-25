package testkit

import (
	"context"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// Google knows the identities by token. Every token works once.
type Google struct {
	Tokens map[string]ports.GoogleIdentity
	Err    error
	used   map[string]bool
}

func (g *Google) Challenge(time.Time) (ports.GoogleChallenge, error) {
	return ports.GoogleChallenge{ClientID: "client", Nonce: "nonce"}, g.Err
}

func (g *Google) Verify(_ context.Context, token string, _ time.Time) (ports.GoogleIdentity, error) {
	if g.Err != nil {
		return ports.GoogleIdentity{}, g.Err
	}
	identity, ok := g.Tokens[token]
	if !ok || g.used[token] {
		return ports.GoogleIdentity{}, domain.ErrInvalidCredentials
	}
	identity.Nonce = token
	return identity, nil
}

func (g *Google) Use(identity ports.GoogleIdentity, _ time.Time) bool {
	if g.used[identity.Nonce] {
		return false
	}
	if g.used == nil {
		g.used = map[string]bool{}
	}
	g.used[identity.Nonce] = true
	return true
}

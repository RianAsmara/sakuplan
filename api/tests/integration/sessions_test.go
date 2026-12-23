//go:build integration

package integration_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/ratelimit"
	"github.com/sakuplan/api/internal/adapters/security"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

type stepClock struct{ now time.Time }

func (c *stepClock) Now() time.Time { return c.now }

func TestPostgresSessions(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()

	ctx := context.Background()
	start := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	clock := &stepClock{now: start}
	ids := system.NewIDGenerator()
	access, err := security.NewJWTManager(security.JWTConfig{Secret: "01234567890123456789012345678901", Issuer: "sakuplan", Audience: "mobile", TTL: 15 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	auth, err := application.NewAuthService(postgres.NewUserRepo(store), postgres.NewSessionRepo(store), postgres.NewAuditRepo(store), testkit.Hasher{}, access, security.NewRefreshManager(), ratelimit.NewMemory(5, 15*time.Minute), ratelimit.NewMemory(100, 15*time.Minute), store, clock, ids, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	register := func(email, agent string) application.TokenPair {
		t.Helper()
		pair, registerErr := auth.Register(ctx, application.RegisterInput{Email: email, Password: "strong-password", DisplayName: "Test", UserAgent: agent, IPAddress: "127.0.0.1", AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1"})
		if registerErr != nil {
			t.Fatal(registerErr)
		}
		return pair
	}
	alice := register("alice@example.com", "phone")
	bob := register("bob@example.com", "bob-phone")

	clock.now = start.Add(time.Hour)
	if _, err = auth.Login(ctx, application.LoginInput{Email: "alice@example.com", Password: "strong-password", UserAgent: "tablet"}); err != nil {
		t.Fatal(err)
	}
	clock.now = start.Add(2 * time.Hour)
	rotated, err := auth.Refresh(ctx, alice.RefreshToken, "phone-updated", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	original, err := access.Parse(alice.AccessToken, start)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := access.Parse(rotated.AccessToken, clock.now)
	if err != nil {
		t.Fatal(err)
	}
	if claims.SessionID == "" || claims.SessionID != original.SessionID {
		t.Fatalf("session ID must survive rotation: %q then %q", original.SessionID, claims.SessionID)
	}

	sessions, err := auth.ListSessions(ctx, alice.User.ID, claims.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 || !sessions[0].Current || sessions[0].UserAgent != "phone-updated" || !sessions[0].CreatedAt.Equal(start) || !sessions[0].LastActiveAt.Equal(clock.now) || sessions[1].UserAgent != "tablet" {
		t.Fatalf("unexpected sessions: %+v", sessions)
	}

	if err = auth.RevokeSession(ctx, bob.User.ID, claims.SessionID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected another user's session to be hidden, got %v", err)
	}
	if rotated, err = auth.Refresh(ctx, rotated.RefreshToken, "phone", "127.0.0.1"); err != nil {
		t.Fatalf("the session must have survived the attempt: %v", err)
	}
	if err = auth.RevokeSession(ctx, alice.User.ID, claims.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err = auth.Refresh(ctx, rotated.RefreshToken, "phone", "127.0.0.1"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected the revoked session to stop refreshing, got %v", err)
	}
	// An expired session is no longer listed.
	clock.now = start.Add(48 * time.Hour)
	if sessions, err = auth.ListSessions(ctx, alice.User.ID, ""); err != nil || len(sessions) != 0 {
		t.Fatalf("expected no active sessions, got %+v, error %v", sessions, err)
	}
}

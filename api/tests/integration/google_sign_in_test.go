//go:build integration

package integration_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/ratelimit"
	"github.com/sakuplan/api/internal/adapters/security"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
	"github.com/sakuplan/api/internal/testkit"
)

func TestPostgresGoogleSignIn(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	ctx := context.Background()
	store, clock, ids := postgres.NewStore(pool), fixedClock{now: time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)}, system.NewIDGenerator()
	users, audits := postgres.NewUserRepo(store), postgres.NewAuditRepo(store)
	access, err := security.NewJWTManager(security.JWTConfig{Secret: "01234567890123456789012345678901", Issuer: "sakuplan", Audience: "mobile", TTL: 15 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	auth, err := application.NewAuthService(users, postgres.NewSessionRepo(store), audits, testkit.Hasher{}, access, security.NewRefreshManager(), ratelimit.NewMemory(50, 15*time.Minute), ratelimit.NewMemory(100, 15*time.Minute), store, clock, ids, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	signIn := func(identity ports.GoogleIdentity, password string) (application.TokenPair, bool, error) {
		google := &testkit.Google{Tokens: map[string]ports.GoogleIdentity{"t": identity}}
		return application.NewGoogleAuthService(auth, google).SignIn(ctx, application.GoogleSignInInput{IDToken: "t", Password: password, AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1", IPAddress: "127.0.0.1"})
	}

	// The same new user at the same time: one account.
	identity := ports.GoogleIdentity{Subject: "g-1", Email: "Baru@gmail.com", EmailVerified: true, Name: "Baru"}
	var wg sync.WaitGroup
	results := make([]error, 6)
	for i := range results {
		wg.Go(func() { _, _, results[i] = signIn(identity, "") })
	}
	wg.Wait()
	for _, err := range results {
		if err != nil && !errors.Is(err, domain.ErrConflict) {
			t.Fatal(err)
		}
	}
	pair, created, err := signIn(identity, "")
	if err != nil || created {
		t.Fatalf("created %v, %v", created, err)
	}
	stored, err := users.GetByGoogleSubject(ctx, "g-1")
	if err != nil || stored.ID != pair.User.ID || stored.PasswordHash != "" || stored.Email != "baru@gmail.com" {
		t.Fatalf("%+v, %v", stored, err)
	}
	if _, err = auth.Refresh(ctx, pair.RefreshToken, "", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}

	old, err := auth.Register(ctx, application.RegisterInput{Email: "lama@gmail.com", Password: "strong-password", DisplayName: "Lama", IPAddress: "127.0.0.1", AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1"})
	if err != nil {
		t.Fatal(err)
	}
	identity = ports.GoogleIdentity{Subject: "g-2", Email: "lama@gmail.com", EmailVerified: true}
	if _, _, err = signIn(identity, ""); !errors.Is(err, domain.ErrGoogleLinkRequired) {
		t.Fatal(err)
	}
	if err = users.LinkGoogle(ctx, old.User.ID, "g-1", clock.now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("one Google account on two users: %v", err)
	}
	if linked, _, err := signIn(identity, "strong-password"); err != nil || linked.User.ID != old.User.ID {
		t.Fatalf("link: %v", err)
	}
	if err = users.LinkGoogle(ctx, old.User.ID, "g-3", clock.now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("the link was replaced: %v", err)
	}

	// A deleted account gives its Google account free.
	if err = users.RequestDeletion(ctx, old.User.ID, clock.now); err != nil {
		t.Fatal(err)
	}
	if _, _, err = signIn(identity, ""); !errors.Is(err, domain.ErrInactiveUser) {
		t.Fatalf("awaiting deletion: %v", err)
	}
	if err = users.Anonymize(ctx, old.User.ID, clock.now); err != nil {
		t.Fatal(err)
	}
	if again, created, err := signIn(identity, ""); err != nil || !created || again.User.ID == old.User.ID {
		t.Fatalf("after deletion: created %v, %v", created, err)
	}
}

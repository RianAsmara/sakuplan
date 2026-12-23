//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/security"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/domain"
)

// A revocation that starts while the same session is rotating must also revoke
// the successor token, which is not committed yet when the revocation begins.
func TestPostgresRevocationCatchesTokenBeingRotated(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	store, cleanup := startPostgres(t)
	defer cleanup()
	ids := system.NewIDGenerator()
	now := time.Now().UTC().Truncate(time.Microsecond)
	user := createUser(t, postgres.NewUserRepo(store), ids, now)

	revocations := map[string]func(family string) error{
		"one session": func(f string) error { return store.RevokeUserSessionFamily(ctx, user.ID, f, now) },
		"family":      func(f string) error { return store.RevokeSessionFamily(ctx, f, now) },
		"all":         func(string) error { return store.RevokeAllSessions(ctx, user.ID, now) },
	}
	for name, revoke := range revocations {
		t.Run(name, func(t *testing.T) {
			session := func(token string, family string) domain.RefreshSession {
				return domain.RefreshSession{ID: ids.New(), UserID: user.ID, FamilyID: family, TokenHash: security.NewRefreshManager().Hash(name + token), ExpiresAt: now.Add(time.Hour), CreatedAt: now}
			}
			original := session("original", ids.New())
			if _, err := store.CreateSession(ctx, original); err != nil {
				t.Fatal(err)
			}
			revoked := make(chan error, 1)
			err := store.WithinTransaction(ctx, func(txctx context.Context) error {
				if _, err := store.RotateSession(txctx, original.ID, session("successor", original.FamilyID), now); err != nil {
					return err
				}
				go func() { revoked <- revoke(original.FamilyID) }()
				// Leave the rotation uncommitted long enough for the revocation to start.
				time.Sleep(300 * time.Millisecond)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if err = <-revoked; err != nil {
				t.Fatal(err)
			}
			live, err := store.ListActiveSessions(ctx, user.ID, now)
			if err != nil {
				t.Fatal(err)
			}
			if len(live) != 0 {
				t.Fatalf("the rotated token survived the revocation: %+v", live)
			}
		})
	}
}

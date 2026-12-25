package application_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/ratelimit"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func TestAccountDeletionRequestAndPurge(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	users, sessions, data, jobs, audits := testkit.NewUsers(), testkit.NewSessions(), &testkit.UserData{}, testkit.NewJobs(), &testkit.Audits{}
	users.ByID["u1"] = domain.User{ID: "u1", Email: "u1@example.com", DisplayName: "U", PasswordHash: "hash:right", Status: domain.UserStatusActive}
	sessions.ByID["s1"] = domain.RefreshSession{ID: "s1", UserID: "u1", FamilyID: "f1", ExpiresAt: now.Add(time.Hour)}
	svc := application.NewAccountDeletionService(users, sessions, data, jobs, audits, testkit.Hasher{}, &testkit.Google{}, ratelimit.NewMemory(2, 15*time.Minute), testkit.UOW{}, testkit.Clock{Time: now}, &testkit.IDs{}, 720*time.Hour)

	for _, confirmation := range []string{"", "hapus", " HAPUS"} {
		if _, err := svc.Request(ctx, "u1", application.RequestDeletionInput{Confirmation: confirmation, Password: "right"}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("confirmation %q: got %v", confirmation, err)
		}
	}
	if err := svc.Purge(ctx, "u1"); !errors.Is(err, domain.ErrConflict) || len(data.Deleted) != 0 {
		t.Fatalf("an active account must not be purged: error %v, deleted %v", err, data.Deleted)
	}

	scheduledFor, err := svc.Request(ctx, "u1", application.RequestDeletionInput{Confirmation: "HAPUS", Password: "right"})
	if err != nil {
		t.Fatal(err)
	}
	if !scheduledFor.Equal(now.Add(720*time.Hour)) || len(jobs.Items) != 1 || !jobs.Items[0].RunAt.Equal(scheduledFor) {
		t.Fatalf("unexpected schedule %v, jobs %+v", scheduledFor, jobs.Items)
	}
	if users.ByID["u1"].Status != domain.UserStatusDeletionPending || sessions.ByID["s1"].RevokedAt == nil {
		t.Fatal("expected a pending user without sessions")
	}
	if _, err = svc.Request(ctx, "u1", application.RequestDeletionInput{Confirmation: "HAPUS", Password: "right"}); !errors.Is(err, domain.ErrInactiveUser) {
		t.Fatalf("expected a second request to be refused, got %v", err)
	}

	for range 2 {
		if err = svc.HandleJob(ctx, jobs.Items[0]); err != nil {
			t.Fatal(err)
		}
	}
	user := users.ByID["u1"]
	if user.Status != domain.UserStatusDeleted || user.Email == "u1@example.com" || user.PasswordHash != "" || len(data.Deleted) != 1 {
		t.Fatalf("unexpected result: user %+v, deleted %v", user, data.Deleted)
	}
	if len(audits.Events) != 2 || audits.Events[0].Action != "user.deletion_requested" || audits.Events[1].Action != "user.deleted" {
		t.Fatalf("unexpected audit trail: %+v", audits.Events)
	}
}

func TestAccountDeletionWrongPasswordChangesNothing(t *testing.T) {
	ctx := context.Background()
	clock := &movingClock{now: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)}
	users, sessions, jobs, audits := testkit.NewUsers(), testkit.NewSessions(), testkit.NewJobs(), &testkit.Audits{}
	before := domain.User{ID: "u1", PasswordHash: "hash:right", Status: domain.UserStatusActive}
	users.ByID["u1"] = before
	sessions.ByID["s1"] = domain.RefreshSession{ID: "s1", UserID: "u1", FamilyID: "f1", ExpiresAt: clock.now.Add(time.Hour)}
	svc := application.NewAccountDeletionService(users, sessions, &testkit.UserData{}, jobs, audits, testkit.Hasher{}, &testkit.Google{}, ratelimit.NewMemory(2, 15*time.Minute), testkit.UOW{}, clock, &testkit.IDs{}, 720*time.Hour)
	request := func(password string, want error) {
		t.Helper()
		if _, err := svc.Request(ctx, "u1", application.RequestDeletionInput{Confirmation: "HAPUS", Password: password}); !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}

	request("guess-one", domain.ErrForbidden)
	request("guess-two", domain.ErrForbidden)
	request("right", domain.ErrRateLimited)
	if users.ByID["u1"] != before || sessions.ByID["s1"].RevokedAt != nil || len(jobs.Items) != 0 {
		t.Fatal("a refused request must not change anything")
	}
	if len(audits.Events) != 2 || audits.Events[0].Action != "user.deletion_denied" || strings.Contains(fmt.Sprint(audits.Events), "guess") {
		t.Fatalf("unexpected audit trail: %+v", audits.Events)
	}

	clock.now = clock.now.Add(15 * time.Minute)
	request("right", nil)
	if users.ByID["u1"].Status != domain.UserStatusDeletionPending {
		t.Fatal("expected the request to succeed once the window has passed")
	}
}

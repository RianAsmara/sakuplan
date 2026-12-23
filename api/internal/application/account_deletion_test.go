package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func TestAccountDeletionRequestAndPurge(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
	users, sessions, data, jobs, audits := testkit.NewUsers(), testkit.NewSessions(), &testkit.UserData{}, testkit.NewJobs(), &testkit.Audits{}
	users.ByID["u1"] = domain.User{ID: "u1", Email: "u1@example.com", DisplayName: "U", PasswordHash: "h", Status: domain.UserStatusActive}
	sessions.ByID["s1"] = domain.RefreshSession{ID: "s1", UserID: "u1", FamilyID: "f1", ExpiresAt: now.Add(time.Hour)}
	svc := application.NewAccountDeletionService(users, sessions, data, jobs, audits, testkit.UOW{}, testkit.Clock{Time: now}, &testkit.IDs{}, 720*time.Hour)

	for _, confirmation := range []string{"", "hapus", " HAPUS"} {
		if _, err := svc.Request(ctx, "u1", confirmation); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("confirmation %q: got %v", confirmation, err)
		}
	}
	if err := svc.Purge(ctx, "u1"); !errors.Is(err, domain.ErrConflict) || len(data.Deleted) != 0 {
		t.Fatalf("an active account must not be purged: error %v, deleted %v", err, data.Deleted)
	}

	scheduledFor, err := svc.Request(ctx, "u1", "HAPUS")
	if err != nil {
		t.Fatal(err)
	}
	if !scheduledFor.Equal(now.Add(720*time.Hour)) || len(jobs.Items) != 1 || !jobs.Items[0].RunAt.Equal(scheduledFor) {
		t.Fatalf("unexpected schedule %v, jobs %+v", scheduledFor, jobs.Items)
	}
	if users.ByID["u1"].Status != domain.UserStatusDeletionPending || sessions.ByID["s1"].RevokedAt == nil {
		t.Fatal("expected a pending user without sessions")
	}
	if _, err = svc.Request(ctx, "u1", "HAPUS"); !errors.Is(err, domain.ErrInactiveUser) {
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

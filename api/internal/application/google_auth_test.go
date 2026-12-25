package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/ratelimit"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
	"github.com/sakuplan/api/internal/testkit"
)

func googleSignIn(t *testing.T) (*application.GoogleAuthService, *application.AuthService, *testkit.Users, *testkit.Audits, *testkit.Google) {
	t.Helper()
	auth, users, audits, _ := loginFixture()
	google := &testkit.Google{Tokens: map[string]ports.GoogleIdentity{}}
	return application.NewGoogleAuthService(auth, google), auth, users, audits, google
}

func TestGoogleRegistersAfterConsent(t *testing.T) {
	ctx := context.Background()
	svc, auth, users, _, google := googleSignIn(t)
	before := len(users.ByID)
	google.Tokens["t1"] = ports.GoogleIdentity{Subject: "g-1", Email: "Baru@Gmail.com", EmailVerified: true, Name: strings.Repeat("é", 60)}
	google.Tokens["t2"] = google.Tokens["t1"]

	if _, _, err := svc.SignIn(ctx, application.GoogleSignInInput{IDToken: "t1", AcceptedTermsVersion: "1"}); !errors.Is(err, domain.ErrGoogleConsentRequired) || len(users.ByID) != before {
		t.Fatalf("without consent: %v, %d users", err, len(users.ByID))
	}
	pair, created, err := svc.SignIn(ctx, application.GoogleSignInInput{IDToken: "t1", AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "2"})
	if err != nil || !created || pair.RefreshToken == "" {
		t.Fatalf("created %v, %v", created, err)
	}
	user := users.ByID[pair.User.ID]
	if user.Email != "baru@gmail.com" || user.GoogleSubject != "g-1" || user.PasswordHash != "" || user.DisplayName != strings.Repeat("é", 50) || user.AcceptedPrivacyVersion != "2" || user.Onboarding.Status != domain.OnboardingPending {
		t.Fatalf("unexpected user %+v", user)
	}
	if _, _, err = svc.SignIn(ctx, application.GoogleSignInInput{IDToken: "t1"}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("a token was used twice: %v", err)
	}
	// Recognized by the id, whatever the email says now.
	google.Tokens["t2"] = ports.GoogleIdentity{Subject: "g-1", Email: "lain@example.com"}
	again, created, err := svc.SignIn(ctx, application.GoogleSignInInput{IDToken: "t2"})
	if err != nil || created || again.User.ID != user.ID {
		t.Fatalf("second sign-in: %v, created %v", err, created)
	}
	// There is no password, so none may work, not even an empty one.
	for _, password := range []string{"", "x", "no account has this password"} {
		if _, err = auth.Login(ctx, application.LoginInput{Email: user.Email, Password: password}); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("password %q: %v", password, err)
		}
	}
}

func TestGoogleLinksOnlyWithThePassword(t *testing.T) {
	ctx := context.Background()
	svc, auth, users, audits, google := googleSignIn(t)
	pair, err := auth.Register(ctx, application.RegisterInput{Email: "lama@gmail.com", Password: "strong-password", DisplayName: "L", AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1", IPAddress: "198.51.100.9"})
	if err != nil {
		t.Fatal(err)
	}
	id := pair.User.ID
	identity := ports.GoogleIdentity{Subject: "g-2", Email: "lama@gmail.com", EmailVerified: true}
	google.Tokens["t1"], google.Tokens["t2"] = identity, identity
	try := func(token, password string, want error) {
		t.Helper()
		// Consent must not turn a refused link into a new account.
		in := application.GoogleSignInInput{IDToken: token, Password: password, AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1"}
		if _, created, got := svc.SignIn(ctx, in); !errors.Is(got, want) || created {
			t.Fatalf("got %v (created %v), want %v", got, created, want)
		}
	}
	try("t1", "", domain.ErrGoogleLinkRequired)
	try("t1", "wrong", domain.ErrInvalidCredentials)
	if users.ByID[id].GoogleSubject != "" {
		t.Fatal("linked without the password")
	}
	try("t1", "strong-password", nil)
	if users.ByID[id].GoogleSubject != "g-2" || users.ByID[id].PasswordHash == "" {
		t.Fatalf("not linked: %+v", users.ByID[id])
	}
	try("t2", "", nil)
	if _, err = auth.Login(ctx, application.LoginInput{Email: "lama@gmail.com", Password: "strong-password"}); err != nil {
		t.Fatalf("the password must keep working: %v", err)
	}
	google.Tokens["t3"] = ports.GoogleIdentity{Subject: "g-other", Email: "lama@gmail.com", EmailVerified: true}
	try("t3", "strong-password", domain.ErrGoogleOtherAccount)
	linked := 0
	for _, event := range audits.Events {
		if event.Action == "user.google_linked" {
			linked++
		}
	}
	if linked != 1 {
		t.Fatalf("%d link events", linked)
	}
}

func TestGoogleSharesThePasswordLimitOfLogin(t *testing.T) {
	ctx := context.Background()
	svc, auth, _, _, google := googleSignIn(t)
	if _, err := auth.Register(ctx, application.RegisterInput{Email: "batas@gmail.com", Password: "strong-password", DisplayName: "L", AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1"}); err != nil {
		t.Fatal(err)
	}
	google.Tokens["t"] = ports.GoogleIdentity{Subject: "g", Email: "batas@gmail.com", EmailVerified: true}
	for range 5 {
		if _, _, err := svc.SignIn(ctx, application.GoogleSignInInput{IDToken: "t", Password: "wrong"}); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatal(err)
		}
	}
	if _, _, err := svc.SignIn(ctx, application.GoogleSignInInput{IDToken: "t", Password: "strong-password"}); !errors.Is(err, domain.ErrRateLimited) {
		t.Fatalf("Google: %v", err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{Email: "batas@gmail.com", Password: "strong-password"}); !errors.Is(err, domain.ErrRateLimited) {
		t.Fatalf("login: %v", err)
	}
}

func TestGoogleRefusals(t *testing.T) {
	ctx := context.Background()
	svc, _, users, audits, google := googleSignIn(t)
	users.ByID["gone"] = domain.User{ID: "gone", Email: "gone@gmail.com", GoogleSubject: "g-gone", Status: domain.UserStatusDeletionPending}
	google.Tokens["gone"] = ports.GoogleIdentity{Subject: "g-gone", Email: "gone@gmail.com", EmailVerified: true}
	google.Tokens["unverified"] = ports.GoogleIdentity{Subject: "g-u", Email: "u@example.com"}
	before := len(users.ByID)
	for token, want := range map[string]error{"gone": domain.ErrInactiveUser, "unverified": domain.ErrForbidden, "bad": domain.ErrInvalidCredentials} {
		if _, _, err := svc.SignIn(ctx, application.GoogleSignInInput{IDToken: token, AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1"}); !errors.Is(err, want) {
			t.Errorf("%s: %v", token, err)
		}
	}
	google.Err = domain.ErrGoogleUnavailable
	if _, _, err := svc.SignIn(ctx, application.GoogleSignInInput{IDToken: "gone"}); !errors.Is(err, domain.ErrGoogleUnavailable) {
		t.Errorf("unavailable: %v", err)
	}
	if len(users.ByID) != before || len(audits.Events) == 0 || audits.Events[len(audits.Events)-1].Reason != "invalid_google_token" && len(audits.Events) != 1 {
		t.Errorf("users %d, audits %+v", len(users.ByID), audits.Events)
	}
}

func TestDeletionWithoutAPasswordNeedsTheSameGoogleAccount(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	users, data := testkit.NewUsers(), &testkit.UserData{}
	users.ByID["g"] = domain.User{ID: "g", GoogleSubject: "g-1", Status: domain.UserStatusActive}
	users.ByID["p"] = domain.User{ID: "p", GoogleSubject: "g-2", PasswordHash: "hash:right", Status: domain.UserStatusActive}
	google := &testkit.Google{Tokens: map[string]ports.GoogleIdentity{"mine": {Subject: "g-1"}, "other": {Subject: "g-2"}, "other2": {Subject: "g-2"}}}
	svc := application.NewAccountDeletionService(users, testkit.NewSessions(), data, testkit.NewJobs(), &testkit.Audits{}, testkit.Hasher{}, google, ratelimit.NewMemory(5, 15*time.Minute), testkit.UOW{}, testkit.Clock{Time: now}, &testkit.IDs{}, time.Hour)
	try := func(user string, in application.RequestDeletionInput, want error) {
		t.Helper()
		in.Confirmation = "HAPUS"
		if _, err := svc.Request(ctx, user, in); !errors.Is(err, want) {
			t.Fatalf("%s %+v: got %v, want %v", user, in, err, want)
		}
	}
	try("g", application.RequestDeletionInput{}, domain.ErrInvalidInput)
	try("g", application.RequestDeletionInput{Password: "right"}, domain.ErrInvalidInput)
	try("g", application.RequestDeletionInput{GoogleIDToken: "other"}, domain.ErrForbidden)
	try("g", application.RequestDeletionInput{GoogleIDToken: "bad"}, domain.ErrForbidden)
	// Who has a password confirms with it.
	try("p", application.RequestDeletionInput{GoogleIDToken: "other2"}, domain.ErrInvalidInput)
	if users.ByID["g"].Status != domain.UserStatusActive || users.ByID["p"].Status != domain.UserStatusActive {
		t.Fatal("deleted without proof")
	}
	if _, err := svc.StartOver(ctx, "g", application.RequestDeletionInput{Confirmation: "KOSONGKAN", GoogleIDToken: "mine"}); err != nil {
		t.Fatal(err)
	}
	try("g", application.RequestDeletionInput{GoogleIDToken: "mine"}, domain.ErrForbidden) // spent
}

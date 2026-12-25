package application_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/ratelimit"
	"github.com/sakuplan/api/internal/adapters/security"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func loginFixture() (*application.AuthService, *testkit.Users, *testkit.Audits, *testkit.Clock) {
	clock := &testkit.Clock{Time: time.Date(2026, 7, 24, 10, 0, 0, 0, time.UTC)}
	users, audits := testkit.NewUsers(), &testkit.Audits{}
	users.ByID["u1"] = domain.User{ID: "u1", Email: "rian@example.com", PasswordHash: "hash:right", Status: domain.UserStatusActive}
	svc, err := application.NewAuthService(users, testkit.NewSessions(), audits, testkit.Hasher{}, testkit.Access{}, &testkit.Refresh{}, ratelimit.NewMemory(5, 15*time.Minute), ratelimit.NewMemory(20, 15*time.Minute), testkit.UOW{}, clock, &testkit.IDs{}, time.Hour)
	if err != nil {
		panic(err)
	}
	return svc, users, audits, clock
}

func TestLoginLimitsPasswordGuesses(t *testing.T) {
	ctx := context.Background()
	login := func(svc *application.AuthService, email, password, ip string) error {
		_, err := svc.Login(ctx, application.LoginInput{Email: email, Password: password, IPAddress: ip})
		return err
	}
	// A known and an unknown email must be indistinguishable.
	for _, email := range []string{"rian@example.com", "nobody@example.com"} {
		t.Run(email, func(t *testing.T) {
			svc, _, audits, clock := loginFixture()
			for i, spelling := range []string{email, strings.ToUpper(email), " " + email, email, email} {
				if err := login(svc, spelling, "wrong", "10.0.0.1"); !errors.Is(err, domain.ErrInvalidCredentials) {
					t.Fatalf("attempt %d: got %v, want invalid credentials", i+1, err)
				}
			}
			if err := login(svc, email, "right", "10.0.0.1"); !errors.Is(err, domain.ErrRateLimited) {
				t.Fatalf("sixth attempt: got %v, want rate limited", err)
			}
			if err := login(svc, email, "wrong", "10.0.0.2"); !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Fatalf("another address has its own budget: got %v", err)
			}
			if len(audits.Events) != 6 {
				t.Fatalf("got %d audit events, want one per failed login", len(audits.Events))
			}
			for _, event := range audits.Events {
				if text := strings.ToLower(fmt.Sprintf("%+v", event)); event.Action != "session.login_failed" || strings.Contains(text, "example.com") || strings.Contains(text, "wrong ") {
					t.Fatalf("unexpected audit event: %+v", event)
				}
			}
			clock.Time = clock.Time.Add(15 * time.Minute)
			if err := login(svc, email, "wrong", "10.0.0.1"); !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Fatalf("after the window: got %v, want invalid credentials", err)
			}
		})
	}

	t.Run("a successful login clears the count", func(t *testing.T) {
		svc, _, _, _ := loginFixture()
		for range 3 {
			for range 4 {
				if err := login(svc, "rian@example.com", "wrong", "10.0.0.1"); !errors.Is(err, domain.ErrInvalidCredentials) {
					t.Fatal(err)
				}
			}
			if err := login(svc, "rian@example.com", "right", "10.0.0.1"); err != nil {
				t.Fatal(err)
			}
		}
	})
	t.Run("a suspended account does not clear the count", func(t *testing.T) {
		svc, users, _, _ := loginFixture()
		user := users.ByID["u1"]
		user.Status = domain.UserStatusSuspended
		users.ByID["u1"] = user
		for range 5 {
			if err := login(svc, "rian@example.com", "right", "10.0.0.1"); !errors.Is(err, domain.ErrInactiveUser) {
				t.Fatal(err)
			}
		}
		if err := login(svc, "rian@example.com", "right", "10.0.0.1"); !errors.Is(err, domain.ErrRateLimited) {
			t.Fatalf("got %v, want rate limited", err)
		}
	})
}

// One address may not try many emails either, and logging in to an account of its
// own must not give it a fresh budget.
func TestLoginLimitsAnAddressAcrossEmails(t *testing.T) {
	svc, _, _, clock := loginFixture() // 20 attempts per address
	login := func(email, password, ip string) error {
		_, err := svc.Login(context.Background(), application.LoginInput{Email: email, Password: password, IPAddress: ip})
		return err
	}
	for i := range 19 {
		if err := login(fmt.Sprintf("guess%d@example.com", i), "wrong", "10.0.0.1"); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("attempt %d: got %v, want invalid credentials", i+1, err)
		}
	}
	if err := login("rian@example.com", "right", "10.0.0.1"); err != nil {
		t.Fatalf("attempt 20: %v", err)
	}
	if err := login("rian@example.com", "right", "10.0.0.1"); !errors.Is(err, domain.ErrRateLimited) {
		t.Fatalf("attempt 21: got %v, want rate limited", err)
	}
	if err := login("rian@example.com", "right", "10.0.0.2"); err != nil {
		t.Fatalf("another address: %v", err)
	}
	clock.Time = clock.Time.Add(15 * time.Minute)
	if err := login("rian@example.com", "right", "10.0.0.1"); err != nil {
		t.Fatalf("after the window: %v", err)
	}
}

// Different spellings of an address, and the addresses one IPv6 customer can pick
// from, share a budget.
func TestLoginLimitNormalizesAddresses(t *testing.T) {
	cases := []struct {
		name, first, second string
		shared              bool
	}{
		{"mapped IPv4", "10.0.0.1", "::ffff:10.0.0.1", true},
		{"mapped IPv4 in hexadecimal", "10.0.0.1", "::FFFF:0a00:0001", true},
		{"spelling of IPv6", "2001:db8::1", "2001:0DB8:0:0::1", true},
		{"the same IPv6 /64", "2001:db8:0:1::1", "2001:db8:0:1:ffff:ffff:ffff:ffff", true},
		{"the next IPv6 /64", "2001:db8:0:1::1", "2001:db8:0:2::1", false},
		{"IPv6 with a zone", "fe80::1%eth0", "fe80::1%eth1", true},
		{"another IPv4 address", "10.0.0.1", "10.0.0.2", false},
		{"another mapped IPv4 address", "::ffff:10.0.0.1", "::ffff:10.0.0.2", false},
	}
	for _, tt := range cases {
		// With one email the limit of 5 is hit first, with many the limit of 20.
		for _, attempts := range []int{5, 20} {
			t.Run(fmt.Sprintf("%s, %d attempts", tt.name, attempts), func(t *testing.T) {
				svc, _, _, _ := loginFixture()
				login := func(email, ip string) error {
					_, err := svc.Login(context.Background(), application.LoginInput{Email: email, Password: "wrong", IPAddress: ip})
					return err
				}
				email := func(i int) string {
					if attempts == 5 {
						return "rian@example.com"
					}
					return fmt.Sprintf("guess%d@example.com", i)
				}
				for i := range attempts {
					if err := login(email(i), tt.first); !errors.Is(err, domain.ErrInvalidCredentials) {
						t.Fatalf("attempt %d: %v", i+1, err)
					}
				}
				if err := login(email(attempts), tt.second); errors.Is(err, domain.ErrRateLimited) != tt.shared {
					t.Errorf("got %v, want a shared limit: %v", err, tt.shared)
				}
			})
		}
	}
}

// countingHasher is the real hasher, with small parameters, and a record of the
// hashes it was asked to verify.
type countingHasher struct {
	*security.Argon2Hasher
	verified []string
}

func (h *countingHasher) Verify(encoded, password string) error {
	h.verified = append(h.verified, encoded)
	return h.Argon2Hasher.Verify(encoded, password)
}

// An unknown email must cost the same password check as a known one, otherwise
// the response time tells which emails exist.
func TestLoginDoesTheSameWorkForAnUnknownEmail(t *testing.T) {
	hasher := &countingHasher{Argon2Hasher: security.NewArgon2Hasher(security.Argon2Config{Memory: 64, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32})}
	hash, err := hasher.Hash("right")
	if err != nil {
		t.Fatal(err)
	}
	users := testkit.NewUsers()
	users.ByID["u1"] = domain.User{ID: "u1", Email: "rian@example.com", PasswordHash: hash, Status: domain.UserStatusActive}
	svc, err := application.NewAuthService(users, testkit.NewSessions(), &testkit.Audits{}, hasher, testkit.Access{}, &testkit.Refresh{}, ratelimit.NewMemory(5, time.Minute), ratelimit.NewMemory(5, time.Minute), testkit.UOW{}, testkit.Clock{}, &testkit.IDs{}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	for _, email := range []string{"rian@example.com", "nobody@example.com"} {
		if _, err = svc.Login(context.Background(), application.LoginInput{Email: email, Password: "wrong"}); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("%s: got %v, want invalid credentials", email, err)
		}
	}
	if len(hasher.verified) != 2 {
		t.Fatalf("got %d password checks for two logins", len(hasher.verified))
	}
	// $argon2id$v=19$m=64,t=1,p=1$salt$key: all but salt and key must match.
	known, unknown := strings.Split(hasher.verified[0], "$"), strings.Split(hasher.verified[1], "$")
	if len(unknown) != 6 || strings.Join(known[:4], "$") != strings.Join(unknown[:4], "$") || len(known[4]) != len(unknown[4]) || len(known[5]) != len(unknown[5]) {
		t.Fatalf("different work: %s and %s", hasher.verified[0], hasher.verified[1])
	}
}

func authFixture() (*application.AuthService, *testkit.Users, *testkit.Sessions, *testkit.Refresh, testkit.Clock) {
	clock := testkit.Clock{Time: time.Date(2026, 7, 24, 10, 0, 0, 0, time.UTC)}
	users := testkit.NewUsers()
	sessions := testkit.NewSessions()
	refresh := &testkit.Refresh{}
	svc, err := application.NewAuthService(users, sessions, &testkit.Audits{}, testkit.Hasher{}, testkit.Access{}, refresh, ratelimit.NewMemory(5, 15*time.Minute), ratelimit.NewMemory(20, 15*time.Minute), testkit.UOW{}, clock, &testkit.IDs{}, 30*24*time.Hour)
	if err != nil {
		panic(err)
	}
	return svc, users, sessions, refresh, clock
}

func TestRegisterCreatesUserAndTokens(t *testing.T) {
	svc, users, _, _, _ := authFixture()
	pair, err := svc.Register(context.Background(), application.RegisterInput{
		Email: "Rian@example.com", Password: "strong-password", DisplayName: "Rian",
		AcceptedTermsVersion: "2026-08-02", AcceptedPrivacyVersion: "2026-08-02",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("expected token pair")
	}
	if len(users.ByID) != 1 {
		t.Fatalf("expected one user, got %d", len(users.ByID))
	}
	stored := users.ByID[pair.User.ID]
	if stored.AcceptedTermsVersion != "2026-08-02" || stored.AcceptedPrivacyVersion != "2026-08-02" {
		t.Fatalf("expected consent versions to be persisted, got %+v", stored)
	}
}

func TestRegisterRejectsMissingConsent(t *testing.T) {
	svc, _, _, _, _ := authFixture()
	_, err := svc.Register(context.Background(), application.RegisterInput{
		Email: "missing-consent@example.com", Password: "strong-password", DisplayName: "No Consent",
	})
	var validation domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestLoginHidesUnknownEmail(t *testing.T) {
	svc, _, _, _, _ := authFixture()
	_, err := svc.Login(context.Background(), application.LoginInput{Email: "missing@example.com", Password: "whatever"})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
}

func TestRefreshRotatesSessionAndRejectsReuse(t *testing.T) {
	svc, _, sessions, refresh, _ := authFixture()
	pair, err := svc.Register(context.Background(), application.RegisterInput{
		Email: "a@example.com", Password: "strong-password", DisplayName: "A",
		AcceptedTermsVersion: "2026-08-02", AcceptedPrivacyVersion: "2026-08-02",
	})
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := svc.Refresh(context.Background(), pair.RefreshToken, "ua", "ip")
	if err != nil {
		t.Fatal(err)
	}
	if rotated.RefreshToken == pair.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
	_, err = svc.Refresh(context.Background(), pair.RefreshToken, "ua", "ip")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected unauthorized reuse, got %v", err)
	}
	old, err := sessions.GetByTokenHash(context.Background(), refresh.Hash(pair.RefreshToken))
	if err != nil {
		t.Fatal(err)
	}
	if old.RevokedAt == nil || old.ReplacedByID == "" {
		t.Fatal("old session not marked rotated")
	}
}

// Registering hashes a password and writes an account, so one address may not
// repeat it without end. It shares the limit with login.
func TestRegisterLimitsAnAddress(t *testing.T) {
	clock := testkit.Clock{Time: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)}
	svc, err := application.NewAuthService(testkit.NewUsers(), testkit.NewSessions(), &testkit.Audits{}, testkit.Hasher{}, testkit.Access{}, &testkit.Refresh{}, ratelimit.NewMemory(5, time.Minute), ratelimit.NewMemory(3, time.Minute), testkit.UOW{}, clock, &testkit.IDs{}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	register := func(n int, address string) error {
		_, err := svc.Register(context.Background(), application.RegisterInput{Email: fmt.Sprintf("u%d@example.com", n), Password: "very-long-password", DisplayName: "U", AcceptedTermsVersion: "1", AcceptedPrivacyVersion: "1", IPAddress: address})
		return err
	}
	for n := range 3 {
		if err := register(n, "10.0.0.1"); err != nil {
			t.Fatalf("registration %d: %v", n, err)
		}
	}
	if err := register(3, "10.0.0.1"); !errors.Is(err, domain.ErrRateLimited) {
		t.Errorf("fourth registration: %v, want ErrRateLimited", err)
	}
	if err := register(4, "10.0.0.2"); err != nil {
		t.Errorf("another address: %v", err)
	}
}

func TestSetPassword(t *testing.T) {
	ctx := context.Background()
	svc, users, audits, _ := loginFixture()
	login := func(password string) (application.TokenPair, error) {
		return svc.Login(ctx, application.LoginInput{Email: "rian@example.com", Password: password})
	}
	old, err := login("right")
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.SetPassword(ctx, "rian@example.com", "too-short"); err == nil {
		t.Error("accepted a password under 12 characters")
	}
	if err = svc.SetPassword(ctx, "nobody@example.com", "a-new-long-password"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown email: %v, want ErrNotFound", err)
	}
	if err = svc.SetPassword(ctx, " Rian@Example.com ", "a-new-long-password"); err != nil {
		t.Fatal(err)
	}
	if _, err = login("right"); err == nil {
		t.Error("the old password still works")
	}
	if _, err = login("a-new-long-password"); err != nil {
		t.Errorf("the new password: %v", err)
	}
	if _, err = svc.Refresh(ctx, old.RefreshToken, "", ""); err == nil {
		t.Error("a session from before still works")
	}
	if !slices.ContainsFunc(audits.Events, func(e domain.AuditEvent) bool {
		return e.Action == "user.password_reset" && e.ActorType == "operator" && e.TargetID == "u1"
	}) {
		t.Error("no audit event")
	}
	suspended := users.ByID["u1"]
	suspended.Status = domain.UserStatusSuspended
	users.ByID["u1"] = suspended
	if err = svc.SetPassword(ctx, "rian@example.com", "a-new-long-password"); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("suspended user: %v, want ErrConflict", err)
	}
}

// A password can be replaced while a login with the old one is being checked.
// That login must not get a session after the others were ended.
func TestLoginLosesToAPasswordChange(t *testing.T) {
	ctx := context.Background()
	users := testkit.NewUsers()
	users.ByID["u1"] = domain.User{ID: "u1", Email: "rian@example.com", PasswordHash: "hash:right", Status: domain.UserStatusActive}
	hasher := &hookHasher{}
	svc, err := application.NewAuthService(users, testkit.NewSessions(), &testkit.Audits{}, hasher, testkit.Access{}, &testkit.Refresh{}, ratelimit.NewMemory(5, time.Minute), ratelimit.NewMemory(5, time.Minute), testkit.UOW{}, testkit.Clock{}, &testkit.IDs{}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	hasher.afterVerify = func() {
		hasher.afterVerify = nil
		if setErr := svc.SetPassword(ctx, "rian@example.com", "a-new-long-password"); setErr != nil {
			t.Fatal(setErr)
		}
	}
	if _, err = svc.Login(ctx, application.LoginInput{Email: "rian@example.com", Password: "right"}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("login with the replaced password: %v, want ErrInvalidCredentials", err)
	}
}

type hookHasher struct {
	testkit.Hasher
	afterVerify func()
}

func (h *hookHasher) Verify(encoded, password string) error {
	err := h.Hasher.Verify(encoded, password)
	if h.afterVerify != nil {
		h.afterVerify()
	}
	return err
}

package application

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

const (
	minPasswordLength = 12
	maxPasswordLength = 128
)

type AuthService struct {
	users      domain.UserRepository
	sessions   domain.SessionRepository
	audits     domain.AuditRepository
	hasher     ports.PasswordHasher
	access     ports.AccessTokenManager
	refresh    ports.RefreshTokenManager
	limiter    ports.AttemptLimiter // per email and address
	addresses  ports.AttemptLimiter // per address: logins with any email, and registrations
	dummyHash  string               // verified when an email is unknown
	uow        ports.UnitOfWork
	clock      ports.Clock
	ids        ports.IDGenerator
	refreshTTL time.Duration
}

func NewAuthService(users domain.UserRepository, sessions domain.SessionRepository, audits domain.AuditRepository, hasher ports.PasswordHasher, access ports.AccessTokenManager, refresh ports.RefreshTokenManager, limiter, addresses ports.AttemptLimiter, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator, refreshTTL time.Duration) (*AuthService, error) {
	// Hashed here, so it always has the parameters new passwords get.
	dummyHash, err := hasher.Hash("no account has this password")
	if err != nil {
		return nil, fmt.Errorf("prepare dummy password hash: %w", err)
	}
	return &AuthService{users: users, sessions: sessions, audits: audits, hasher: hasher, access: access, refresh: refresh, limiter: limiter, addresses: addresses, dummyHash: dummyHash, uow: uow, clock: clock, ids: ids, refreshTTL: refreshTTL}, nil
}

type RegisterInput struct {
	Email, Password, DisplayName, UserAgent, IPAddress string
	AcceptedTermsVersion, AcceptedPrivacyVersion       string
}

type LoginInput struct {
	Email, Password, UserAgent, IPAddress string
}

type TokenPair struct {
	AccessToken   string
	AccessExpiry  time.Time
	RefreshToken  string
	RefreshExpiry time.Time
	User          domain.User
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (TokenPair, error) {
	in.Email = domain.NormalizeEmail(in.Email)
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	in.AcceptedTermsVersion = strings.TrimSpace(in.AcceptedTermsVersion)
	in.AcceptedPrivacyVersion = strings.TrimSpace(in.AcceptedPrivacyVersion)
	if in.Email == "" || len(in.Email) > 254 || !strings.Contains(in.Email, "@") || len(in.Password) < minPasswordLength || len(in.Password) > maxPasswordLength || in.DisplayName == "" || len(in.DisplayName) > 100 {
		return TokenPair{}, domain.ValidationError{Fields: []domain.FieldError{{Field: "credentials", Message: "valid email, display name, and password of at least 12 characters are required"}}}
	}
	if in.AcceptedTermsVersion == "" || len(in.AcceptedTermsVersion) > 32 || in.AcceptedPrivacyVersion == "" || len(in.AcceptedPrivacyVersion) > 32 {
		return TokenPair{}, domain.ValidationError{Fields: []domain.FieldError{{Field: "consent", Message: "accepted terms and privacy policy versions are required"}}}
	}
	now := s.clock.Now()
	if !s.addresses.Take(addressKey(in.IPAddress), now) {
		return TokenPair{}, domain.ErrRateLimited
	}
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return TokenPair{}, fmt.Errorf("hash password: %w", err)
	}
	user := newUser(s.ids.New(), in.Email, in.DisplayName, in.AcceptedTermsVersion, in.AcceptedPrivacyVersion, now)
	user.PasswordHash = hash
	return s.createUser(ctx, user, in.UserAgent, in.IPAddress, now)
}

func newUser(id, email, displayName, terms, privacy string, now time.Time) domain.User {
	return domain.User{ID: id, Email: email, DisplayName: displayName, Status: domain.UserStatusActive, Role: domain.RoleUser, Currency: "IDR", Timezone: "Asia/Jakarta", Payday: 25, Onboarding: domain.OnboardingState{Status: domain.OnboardingPending}, AcceptedTermsVersion: terms, AcceptedPrivacyVersion: privacy, CreatedAt: now, UpdatedAt: now}
}

// createUser stores a new user and signs them in.
func (s *AuthService) createUser(ctx context.Context, user domain.User, userAgent, ip string, now time.Time) (TokenPair, error) {
	var pair TokenPair
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		created, err := s.users.Create(txctx, user)
		if err != nil {
			return err
		}
		pair, err = s.newSession(txctx, created, userAgent, ip, now)
		if err != nil {
			return err
		}
		return s.audit(txctx, created.ID, "user.registered", "user", created.ID, now)
	})
	if err != nil {
		return TokenPair{}, err
	}
	return pair, nil
}

// Login limits attempts per email and client address, and more loosely per
// address over all emails. An unknown email runs into the same limits and costs
// the same password check, so neither tells which emails exist.
func (s *AuthService) Login(ctx context.Context, in LoginInput) (TokenPair, error) {
	in.Email = domain.NormalizeEmail(in.Email)
	if in.Email == "" || len(in.Email) > 254 || in.Password == "" || len(in.Password) > 128 {
		return TokenPair{}, domain.ErrInvalidCredentials
	}
	now := s.clock.Now()
	address := addressKey(in.IPAddress)
	limitKey := loginLimitKey(in.Email, in.IPAddress)
	// A success does not reset the address: with one account of their own, anybody
	// could then keep guessing at the others.
	if !s.addresses.Take(address, now) || !s.limiter.Take(limitKey, now) {
		return TokenPair{}, domain.ErrRateLimited
	}
	user, err := s.users.GetByEmail(ctx, in.Email)
	if errors.Is(err, domain.ErrNotFound) {
		_ = s.hasher.Verify(s.dummyHash, in.Password) // for its duration only
		return TokenPair{}, s.denyLogin(ctx, domain.AuditEvent{ActorType: "anonymous", Reason: "unknown_account"}, now)
	}
	if err != nil {
		return TokenPair{}, err
	}
	hash := user.PasswordHash
	if hash == "" { // registered with Google: same work, always refused
		hash = s.dummyHash
	}
	if s.hasher.Verify(hash, in.Password) != nil || user.PasswordHash == "" {
		return TokenPair{}, s.denyLogin(ctx, domain.AuditEvent{ActorType: "user", ActorID: user.ID, TargetID: user.ID, Reason: "wrong_password"}, now)
	}
	if user.Status != domain.UserStatusActive {
		return TokenPair{}, domain.ErrInactiveUser
	}
	var pair TokenPair
	err = s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		// Checking the password takes a while. If the password or the status was
		// changed meanwhile, this session would outlive the revocation.
		current, txErr := s.users.GetForUpdate(txctx, user.ID)
		if txErr != nil {
			return txErr
		}
		if current.PasswordHash != user.PasswordHash {
			return domain.ErrInvalidCredentials
		}
		if current.Status != domain.UserStatusActive {
			return domain.ErrInactiveUser
		}
		pair, txErr = s.newSession(txctx, current, in.UserAgent, in.IPAddress, now)
		return txErr
	})
	if err != nil {
		return TokenPair{}, err
	}
	s.limiter.Reset(limitKey)
	_ = s.audit(ctx, user.ID, "session.login", "user", user.ID, now)
	return pair, nil
}

func loginLimitKey(email, ip string) string { return "login:" + email + ":" + addressKey(ip) }

// addressKey is what limits count an address under. One IPv6 customer gets a
// whole /64 to choose addresses from, so that counts as one.
func addressKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	return netip.PrefixFrom(addr, 64).Masked().String()
}

// denyLogin records a failed login. The event never holds the email or password.
func (s *AuthService) denyLogin(ctx context.Context, event domain.AuditEvent, now time.Time) error {
	event.ID, event.Action, event.TargetType, event.OccurredAt = s.ids.New(), "session.login_failed", "user", now
	if err := s.audits.Append(ctx, event); err != nil {
		return err
	}
	return domain.ErrInvalidCredentials
}

func (s *AuthService) Refresh(ctx context.Context, plain string, userAgent, ip string) (TokenPair, error) {
	now := s.clock.Now()
	hash := s.refresh.Hash(plain)
	current, err := s.sessions.GetByTokenHash(ctx, hash)
	if err != nil {
		return TokenPair{}, domain.ErrUnauthorized
	}
	if current.RevokedAt != nil {
		if current.ReplacedByID != "" {
			_ = s.sessions.RevokeFamily(ctx, current.FamilyID, now)
		}
		return TokenPair{}, domain.ErrUnauthorized
	}
	if !current.ExpiresAt.After(now) {
		return TokenPair{}, domain.ErrUnauthorized
	}
	user, err := s.users.GetByID(ctx, current.UserID)
	if err != nil || user.Status != domain.UserStatusActive {
		return TokenPair{}, domain.ErrUnauthorized
	}
	newPlain, newHash, err := s.refresh.Generate()
	if err != nil {
		return TokenPair{}, err
	}
	replacement := domain.RefreshSession{ID: s.ids.New(), UserID: user.ID, FamilyID: current.FamilyID, TokenHash: newHash, ExpiresAt: now.Add(s.refreshTTL), CreatedAt: now, UserAgent: userAgent, IPAddress: ip}
	if _, err = s.sessions.Rotate(ctx, current.ID, replacement, now); err != nil {
		return TokenPair{}, err
	}
	access, accessExpiry, err := s.access.Issue(user.ID, current.FamilyID, user.Role, now)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, AccessExpiry: accessExpiry, RefreshToken: newPlain, RefreshExpiry: replacement.ExpiresAt, User: user}, nil
}

func (s *AuthService) Logout(ctx context.Context, plain string) error {
	session, err := s.sessions.GetByTokenHash(ctx, s.refresh.Hash(plain))
	if err != nil {
		return nil
	}
	// The whole family, so that a token rotated while the user logs out dies too.
	return s.sessions.RevokeFamily(ctx, session.FamilyID, s.clock.Now())
}

func (s *AuthService) LogoutAll(ctx context.Context, userID string) error {
	return s.sessions.RevokeAllForUser(ctx, userID, s.clock.Now())
}

// SetPassword is for the operator of the server: no client can reach it. It ends
// every session of the user.
func (s *AuthService) SetPassword(ctx context.Context, email, password string) error {
	if len(password) < minPasswordLength || len(password) > maxPasswordLength {
		return domain.ValidationError{Fields: []domain.FieldError{{Field: "password", Message: "password of 12 to 128 characters is required"}}}
	}
	user, err := s.users.GetByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil {
		return err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	now := s.clock.Now()
	return s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		if err := s.users.SetPasswordHash(txctx, user.ID, hash, now); err != nil {
			return err
		}
		if err := s.sessions.RevokeAllForUser(txctx, user.ID, now); err != nil {
			return err
		}
		return s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "operator", Action: "user.password_reset", TargetType: "user", TargetID: user.ID, OccurredAt: now})
	})
}

func (s *AuthService) newSession(ctx context.Context, user domain.User, userAgent, ip string, now time.Time) (TokenPair, error) {
	plain, hash, err := s.refresh.Generate()
	if err != nil {
		return TokenPair{}, err
	}
	session := domain.RefreshSession{ID: s.ids.New(), UserID: user.ID, FamilyID: s.ids.New(), TokenHash: hash, ExpiresAt: now.Add(s.refreshTTL), CreatedAt: now, UserAgent: userAgent, IPAddress: ip}
	if _, err = s.sessions.Create(ctx, session); err != nil {
		return TokenPair{}, err
	}
	access, expiry, err := s.access.Issue(user.ID, session.FamilyID, user.Role, now)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, AccessExpiry: expiry, RefreshToken: plain, RefreshExpiry: session.ExpiresAt, User: user}, nil
}

func (s *AuthService) audit(ctx context.Context, actorID, action, targetType, targetID string, now time.Time) error {
	if s.audits == nil {
		return nil
	}
	return s.audits.Append(ctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: actorID, Action: action, TargetType: targetType, TargetID: targetID, OccurredAt: now})
}

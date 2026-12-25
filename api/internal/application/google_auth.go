package application

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// GoogleAuthService signs users in with a Google account (AUTH-007). It opens
// the same sessions as AuthService and shares its attempt limits.
type GoogleAuthService struct {
	auth   *AuthService
	google ports.GoogleIdentityProvider
}

func NewGoogleAuthService(auth *AuthService, google ports.GoogleIdentityProvider) *GoogleAuthService {
	return &GoogleAuthService{auth: auth, google: google}
}

type GoogleSignInInput struct {
	IDToken string
	// Password links the Google account to the account that has its email.
	Password string
	// The accepted versions let a new account be created.
	AcceptedTermsVersion, AcceptedPrivacyVersion string
	UserAgent, IPAddress                         string
}

func (s *GoogleAuthService) Challenge() (ports.GoogleChallenge, error) {
	return s.google.Challenge(s.auth.clock.Now())
}

// SignIn recognizes a user by the Google account id only. An email can be given
// to somebody else, and SakuPlan never checked who registered with it, so an
// account with the same email is linked only by its password. It reports whether
// the user is new.
//
// ErrGoogleLinkRequired and ErrGoogleConsentRequired leave the token usable: the
// same request is sent again with the password or the consent.
func (s *GoogleAuthService) SignIn(ctx context.Context, in GoogleSignInInput) (pair TokenPair, created bool, err error) {
	now := s.auth.clock.Now()
	if !s.auth.addresses.Take(addressKey(in.IPAddress), now) {
		return TokenPair{}, false, domain.ErrRateLimited
	}
	identity, err := s.google.Verify(ctx, in.IDToken, now)
	if errors.Is(err, domain.ErrInvalidCredentials) {
		if err = s.auth.denyLogin(ctx, domain.AuditEvent{ActorType: "anonymous", Reason: "invalid_google_token"}, now); errors.Is(err, domain.ErrInvalidCredentials) {
			err = domain.ErrGoogleToken
		}
		return TokenPair{}, false, err
	}
	if err != nil {
		return TokenPair{}, false, err
	}
	user, err := s.auth.users.GetByGoogleSubject(ctx, identity.Subject)
	if err == nil {
		pair, err = s.open(ctx, user, identity, in, now, false)
		return pair, false, err
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return TokenPair{}, false, err
	}
	identity.Email = domain.NormalizeEmail(identity.Email)
	if !identity.EmailVerified || len(identity.Email) > 254 || !strings.Contains(identity.Email, "@") {
		return TokenPair{}, false, domain.ErrForbidden
	}
	user, err = s.auth.users.GetByEmail(ctx, identity.Email)
	if errors.Is(err, domain.ErrNotFound) {
		pair, err = s.register(ctx, identity, in, now)
		return pair, err == nil, err
	}
	if err != nil {
		return TokenPair{}, false, err
	}
	pair, err = s.link(ctx, user, identity, in, now)
	return pair, false, err
}

// open starts a session, after linking the Google account if asked to.
func (s *GoogleAuthService) open(ctx context.Context, user domain.User, identity ports.GoogleIdentity, in GoogleSignInInput, now time.Time, link bool) (TokenPair, error) {
	if user.Status != domain.UserStatusActive {
		return TokenPair{}, domain.ErrInactiveUser
	}
	if !s.google.Use(identity, now) {
		return TokenPair{}, domain.ErrGoogleToken
	}
	var pair TokenPair
	err := s.auth.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		// As in Login: what was checked may have changed meanwhile.
		current, err := s.auth.users.GetForUpdate(txctx, user.ID)
		if err != nil {
			return err
		}
		if current.Status != domain.UserStatusActive {
			return domain.ErrInactiveUser
		}
		if current.GoogleSubject != user.GoogleSubject || (link && current.PasswordHash != user.PasswordHash) {
			return domain.ErrInvalidCredentials
		}
		if link {
			if err = s.auth.users.LinkGoogle(txctx, user.ID, identity.Subject, now); err != nil {
				return err
			}
			current.GoogleSubject = identity.Subject
			if err = s.auth.audit(txctx, user.ID, "user.google_linked", "user", user.ID, now); err != nil {
				return err
			}
		}
		if pair, err = s.auth.newSession(txctx, current, in.UserAgent, in.IPAddress, now); err != nil {
			return err
		}
		return s.auth.audit(txctx, user.ID, "session.login_google", "user", user.ID, now)
	})
	if err != nil {
		return TokenPair{}, err
	}
	return pair, nil
}

func (s *GoogleAuthService) link(ctx context.Context, user domain.User, identity ports.GoogleIdentity, in GoogleSignInInput, now time.Time) (TokenPair, error) {
	if user.GoogleSubject != "" || user.PasswordHash == "" {
		return TokenPair{}, domain.ErrGoogleOtherAccount
	}
	if in.Password == "" {
		return TokenPair{}, domain.ErrGoogleLinkRequired
	}
	if len(in.Password) > maxPasswordLength {
		return TokenPair{}, domain.ErrInvalidCredentials
	}
	// The key of Login, so this is no second way to guess.
	limitKey := loginLimitKey(user.Email, in.IPAddress)
	if !s.auth.limiter.Take(limitKey, now) {
		return TokenPair{}, domain.ErrRateLimited
	}
	if s.auth.hasher.Verify(user.PasswordHash, in.Password) != nil {
		return TokenPair{}, s.auth.denyLogin(ctx, domain.AuditEvent{ActorType: "user", ActorID: user.ID, TargetID: user.ID, Reason: "wrong_password"}, now)
	}
	pair, err := s.open(ctx, user, identity, in, now, true)
	if err == nil {
		s.auth.limiter.Reset(limitKey)
	}
	return pair, err
}

func (s *GoogleAuthService) register(ctx context.Context, identity ports.GoogleIdentity, in GoogleSignInInput, now time.Time) (TokenPair, error) {
	terms, privacy := strings.TrimSpace(in.AcceptedTermsVersion), strings.TrimSpace(in.AcceptedPrivacyVersion)
	if terms == "" || privacy == "" {
		return TokenPair{}, domain.ErrGoogleConsentRequired
	}
	if len(terms) > 32 || len(privacy) > 32 {
		return TokenPair{}, domain.ErrInvalidInput
	}
	user := newUser(s.auth.ids.New(), identity.Email, googleDisplayName(identity), terms, privacy, now)
	user.GoogleSubject = identity.Subject
	if !s.google.Use(identity, now) {
		return TokenPair{}, domain.ErrGoogleToken
	}
	return s.auth.createUser(ctx, user, in.UserAgent, in.IPAddress, now)
}

// googleDisplayName fits the name into the 100 bytes a display name may have.
func googleDisplayName(identity ports.GoogleIdentity) string {
	name := strings.TrimSpace(identity.Name)
	if name == "" {
		name, _, _ = strings.Cut(identity.Email, "@")
	}
	for len(name) > 100 {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	return strings.TrimSpace(name)
}

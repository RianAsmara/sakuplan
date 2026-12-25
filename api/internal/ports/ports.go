package ports

import (
	"context"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() string
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(encoded, password string) error
}

type AccessClaims struct {
	UserID string
	Role   domain.UserRole
	// SessionID is empty for tokens issued before the sid claim existed.
	SessionID string
}

type AccessTokenManager interface {
	Issue(userID, sessionID string, role domain.UserRole, now time.Time) (string, time.Time, error)
	Parse(token string, now time.Time) (AccessClaims, error)
}

type RefreshTokenManager interface {
	Generate() (plain, hash string, err error)
	Hash(plain string) string
}

// AttemptLimiter guards operations that must not be guessed at. Take counts the
// attempt before its outcome is known, so parallel requests cannot exceed the
// limit; Reset forgets a key's attempts once one succeeds.
type AttemptLimiter interface {
	Take(key string, now time.Time) bool
	Reset(key string)
}

// GoogleChallenge is what the app needs to ask Google for an ID token.
type GoogleChallenge struct {
	ClientID, Nonce string
}

// GoogleIdentity is what a verified ID token says. Only Subject identifies the
// account; the email can change or pass to somebody else.
type GoogleIdentity struct {
	Subject, Email, Name, Nonce string
	EmailVerified               bool
}

// GoogleIdentityProvider verifies ID tokens made for a challenge. Use marks the
// token as spent and reports false when it already was.
type GoogleIdentityProvider interface {
	Challenge(now time.Time) (GoogleChallenge, error)
	Verify(ctx context.Context, idToken string, now time.Time) (GoogleIdentity, error)
	Use(identity GoogleIdentity, now time.Time) bool
}

type UnitOfWork interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}

type HealthChecker interface {
	Ping(context.Context) error
}

// SuggestionFacts is everything the AI provider receives about a suggestion.
type SuggestionFacts struct {
	ReasonCode      domain.SuggestionReason
	CategoryName    string
	AverageAmount   domain.Money
	CurrentAmount   domain.Money
	SuggestedAmount domain.Money
}

// SuggestionExplainer returns untrusted text; callers must sanitize it.
type SuggestionExplainer interface {
	Explain(context.Context, SuggestionFacts) (string, error)
}

package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Money int64

func NewMoney(v int64) (Money, error) {
	if v < 0 {
		return 0, ErrInvalidAmount
	}
	return Money(v), nil
}

func (m Money) Int64() int64      { return int64(m) }
func (m Money) Add(v Money) Money { return m + v }
func (m Money) Sub(v Money) Money { return m - v }

var (
	ErrInvalidInput        = errors.New("invalid input")
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("conflict")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInactiveUser        = errors.New("user is not active")
	ErrIdempotencyConflict = errors.New("idempotency key reused with different payload")
	ErrBudgetOverallocated = errors.New("budget allocations exceed available income")
	ErrRateLimited         = errors.New("too many attempts, try again later")
	ErrSameAccountTransfer = errors.New("source and destination accounts must differ")

	// ErrGoogleToken is an ErrInvalidCredentials that a new sign-in at Google solves.
	ErrGoogleToken           = fmt.Errorf("google token: %w", ErrInvalidCredentials)
	ErrGoogleUnavailable     = errors.New("sign-in with Google is not available now")
	ErrGoogleLinkRequired    = errors.New("an account with this email exists; its password is needed to link Google")
	ErrGoogleConsentRequired = errors.New("the terms and privacy policy must be accepted to create the account")
	ErrGoogleOtherAccount    = errors.New("the account with this email uses another Google account")
)

// BudgetShortfallError reports a budget whose obligations exceed its income. The
// user may activate it anyway, so it carries the figures to show (BUD-004).
type BudgetShortfallError struct {
	ExpectedIncome    Money
	FixedBills        Money
	SavingsCommitment Money
	MinimumBuffer     Money
	Allocations       Money
	Shortfall         Money
}

func (e BudgetShortfallError) Error() string { return "budget obligations exceed the expected income" }

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string { return "validation failed" }

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateDateRange(start, end time.Time) error {
	if start.IsZero() || end.IsZero() || end.Before(start) {
		return fmt.Errorf("%w: invalid date range", ErrInvalidInput)
	}
	return nil
}

type Page struct {
	Limit  int
	Cursor string
}

func (p Page) Normalized() Page {
	if p.Limit <= 0 {
		p.Limit = 50
	}
	if p.Limit > 200 {
		p.Limit = 200
	}
	return p
}

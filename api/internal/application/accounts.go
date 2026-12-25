package application

import (
	"context"
	"strings"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

type AccountService struct {
	repo   domain.AccountRepository
	bills  domain.BillRepository
	txs    domain.TransactionRepository
	audits domain.AuditRepository
	uow    ports.UnitOfWork
	clock  ports.Clock
	ids    ports.IDGenerator
}

func NewAccountService(repo domain.AccountRepository, bills domain.BillRepository, txs domain.TransactionRepository, audits domain.AuditRepository, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *AccountService {
	return &AccountService{repo: repo, bills: bills, txs: txs, audits: audits, uow: uow, clock: clock, ids: ids}
}

type CreateAccountInput struct {
	Name           string
	Type           domain.AccountType
	Currency       string
	InitialBalance domain.Money
	Spendable      bool
}

func (s *AccountService) Create(ctx context.Context, userID string, in CreateAccountInput) (domain.FinancialAccount, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 100 || in.InitialBalance < 0 || !validAccountType(in.Type) {
		return domain.FinancialAccount{}, domain.ErrInvalidInput
	}
	in.Currency = strings.ToUpper(strings.TrimSpace(in.Currency))
	if in.Currency == "" {
		in.Currency = "IDR"
	}
	if len(in.Currency) != 3 {
		return domain.FinancialAccount{}, domain.ErrInvalidInput
	}
	now := s.clock.Now()
	return s.repo.Create(ctx, domain.FinancialAccount{ID: s.ids.New(), UserID: userID, Name: in.Name, Type: in.Type, Currency: in.Currency, InitialBalance: in.InitialBalance, Spendable: in.Spendable, CreatedAt: now, UpdatedAt: now})
}
func (s *AccountService) List(ctx context.Context, userID string, archived bool) ([]domain.FinancialAccount, error) {
	return s.repo.List(ctx, userID, archived)
}
func (s *AccountService) Get(ctx context.Context, userID, id string) (domain.FinancialAccount, error) {
	return s.repo.Get(ctx, userID, id)
}
func (s *AccountService) Balance(ctx context.Context, userID, id string) (domain.Money, error) {
	return s.repo.Balance(ctx, userID, id)
}

type UpdateAccountInput struct {
	Name           string
	Type           domain.AccountType
	InitialBalance domain.Money
	Spendable      bool
}

// Update corrects an account as if it had been entered this way from the start
// (ACC-002). Every value is absolute, so a repeated request changes nothing more.
func (s *AccountService) Update(ctx context.Context, userID, id string, in UpdateAccountInput) (domain.FinancialAccount, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 100 || in.InitialBalance < 0 || !validAccountType(in.Type) {
		return domain.FinancialAccount{}, domain.ErrInvalidInput
	}
	var out domain.FinancialAccount
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		account, err := s.repo.GetForUpdate(txctx, userID, id)
		if err != nil {
			return err
		}
		if account.ArchivedAt != nil {
			return domain.ErrConflict
		}
		now := s.clock.Now()
		account.Name, account.Type, account.InitialBalance, account.Spendable, account.UpdatedAt = in.Name, in.Type, in.InitialBalance, in.Spendable, now
		if out, err = s.repo.Update(txctx, account); err != nil {
			return err
		}
		return s.audit(txctx, userID, "account.updated", id, now)
	})
	if err != nil {
		return domain.FinancialAccount{}, err
	}
	return out, nil
}

type ArchiveAccountInput struct {
	// ExpectedBalance is what the user saw when deciding about the money.
	ExpectedBalance domain.Money `json:"expected_balance"`
	// MoveBalanceTo receives what is left. When empty, the money stays on the
	// archived account and is no longer liquid.
	MoveBalanceTo string `json:"move_balance_to_account_id,omitempty"`
	// MoveBillsTo pays the bills from now on. Required while a bill is active.
	MoveBillsTo string `json:"move_bills_to_account_id,omitempty"`
}

// Archive takes an account out of use and keeps its history (ACC-004). Archiving
// an archived account changes nothing, so the request can be repeated.
func (s *AccountService) Archive(ctx context.Context, userID, id string, in ArchiveAccountInput) (domain.FinancialAccount, error) {
	if in.MoveBalanceTo == id || in.MoveBillsTo == id || (in.MoveBalanceTo != "" && in.ExpectedBalance <= 0) {
		return domain.FinancialAccount{}, domain.ErrInvalidInput
	}
	var out domain.FinancialAccount
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		account, err := s.repo.GetForUpdate(txctx, userID, id)
		if err != nil {
			return err
		}
		if account.ArchivedAt != nil {
			out = account
			return nil
		}
		balance, err := s.repo.Balance(txctx, userID, id)
		if err != nil {
			return err
		}
		if balance != in.ExpectedBalance {
			return domain.ErrConflict
		}
		now := s.clock.Now()
		if err = s.moveBills(txctx, userID, id, in.MoveBillsTo, now); err != nil {
			return err
		}
		if in.MoveBalanceTo != "" {
			if err = s.moveBalance(txctx, account, in, now); err != nil {
				return err
			}
		}
		if err = s.repo.Archive(txctx, userID, id, now); err != nil {
			return err
		}
		account.ArchivedAt, account.UpdatedAt = &now, now
		out = account
		return s.audit(txctx, userID, "account.archived", id, now)
	})
	if err != nil {
		return domain.FinancialAccount{}, err
	}
	return out, nil
}

func (s *AccountService) moveBills(ctx context.Context, userID, from, to string, now time.Time) error {
	if to != "" {
		if _, err := s.openAccount(ctx, userID, to); err != nil {
			return err
		}
		return s.bills.MoveToAccount(ctx, userID, from, to, now)
	}
	active, err := s.bills.List(ctx, userID, true)
	if err != nil {
		return err
	}
	for _, bill := range active {
		if bill.AccountID == from {
			return domain.ErrConflict
		}
	}
	return nil
}

func (s *AccountService) moveBalance(ctx context.Context, from domain.FinancialAccount, in ArchiveAccountInput, now time.Time) error {
	to, err := s.openAccount(ctx, from.UserID, in.MoveBalanceTo)
	if err != nil {
		return err
	}
	if to.Currency != from.Currency {
		return domain.ErrConflict
	}
	hash, err := canonicalHash(in)
	if err != nil {
		return err
	}
	id := s.ids.New()
	_, err = s.txs.Create(ctx, domain.Transaction{
		ID: id, UserID: from.UserID, Type: domain.TransactionTransfer, Amount: in.ExpectedBalance, OccurredAt: now, Note: "Sisa saldo " + from.Name,
		// Its own key: a repeated request stops at the archived account.
		IdempotencyKey: id, IdempotencyOperation: "account.archive", RequestHash: hash, CreatedAt: now,
		Entries: []domain.TransactionEntry{
			{ID: s.ids.New(), TransactionID: id, AccountID: from.ID, Direction: domain.EntryDebit, Amount: in.ExpectedBalance},
			{ID: s.ids.New(), TransactionID: id, AccountID: to.ID, Direction: domain.EntryCredit, Amount: in.ExpectedBalance},
		},
	})
	return err
}

func (s *AccountService) openAccount(ctx context.Context, userID, id string) (domain.FinancialAccount, error) {
	account, err := s.repo.GetForEntry(ctx, userID, id)
	if err == nil && account.ArchivedAt != nil {
		err = domain.ErrConflict
	}
	return account, err
}

// Restore brings an archived account back with everything it held.
func (s *AccountService) Restore(ctx context.Context, userID, id string) (domain.FinancialAccount, error) {
	var out domain.FinancialAccount
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		account, err := s.repo.GetForUpdate(txctx, userID, id)
		if err != nil {
			return err
		}
		out = account
		if account.ArchivedAt == nil {
			return nil
		}
		now := s.clock.Now()
		if err = s.repo.Restore(txctx, userID, id, now); err != nil {
			return err
		}
		out.ArchivedAt, out.UpdatedAt = nil, now
		return s.audit(txctx, userID, "account.restored", id, now)
	})
	if err != nil {
		return domain.FinancialAccount{}, err
	}
	return out, nil
}

func (s *AccountService) audit(ctx context.Context, userID, action, id string, now time.Time) error {
	return s.audits.Append(ctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: action, TargetType: "account", TargetID: id, OccurredAt: now})
}

func validAccountType(value domain.AccountType) bool {
	switch value {
	case domain.AccountCash, domain.AccountBank, domain.AccountEWallet, domain.AccountSavings, domain.AccountOther:
		return true
	default:
		return false
	}
}

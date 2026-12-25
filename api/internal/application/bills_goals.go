package application

import (
	"context"
	"strings"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

type BillService struct {
	repo       domain.BillRepository
	accounts   domain.AccountRepository
	categories domain.CategoryRepository
	txs        domain.TransactionRepository
	audits     domain.AuditRepository
	uow        ports.UnitOfWork
	clock      ports.Clock
	ids        ports.IDGenerator
}

func NewBillService(repo domain.BillRepository, accounts domain.AccountRepository, categories domain.CategoryRepository, txs domain.TransactionRepository, audits domain.AuditRepository, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *BillService {
	return &BillService{repo: repo, accounts: accounts, categories: categories, txs: txs, audits: audits, uow: uow, clock: clock, ids: ids}
}

// maxFirstDueDays limits how far from today a first due date may lie.
const maxFirstDueDays = 366

// Create adds a bill. FirstDueDate is optional and must be a date the due day
// gives.
func (s *BillService) Create(ctx context.Context, user domain.User, b domain.RecurringBill) (domain.RecurringBill, error) {
	b.Name = strings.TrimSpace(b.Name)
	if b.Frequency == "" {
		b.Frequency = domain.BillMonthly
	}
	if b.Name == "" || len(b.Name) > 100 || b.Amount <= 0 || b.DueDay < 1 || b.DueDay > 31 || b.Frequency != domain.BillMonthly || b.ReminderDays < 0 || b.ReminderDays > 90 {
		return domain.RecurringBill{}, domain.ErrInvalidInput
	}
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return domain.RecurringBill{}, err
	}
	if !b.FirstDueDate.IsZero() {
		first := domain.CalendarDate(b.FirstDueDate)
		today := domain.CalendarDate(now)
		if !first.Equal(domain.DateWithClampedDay(first.Year(), first.Month(), b.DueDay)) || first.Before(today.AddDate(0, 0, -maxFirstDueDays)) || first.After(today.AddDate(0, 0, maxFirstDueDays)) {
			return domain.RecurringBill{}, domain.ErrInvalidInput
		}
		b.FirstDueDate = first
	}
	account, err := s.accounts.Get(ctx, user.ID, b.AccountID)
	if err != nil {
		return domain.RecurringBill{}, err
	}
	if account.ArchivedAt != nil {
		return domain.RecurringBill{}, domain.ErrConflict
	}
	category, err := s.categories.Get(ctx, user.ID, b.CategoryID)
	if err != nil {
		return domain.RecurringBill{}, err
	}
	if category.Kind != domain.CategoryExpense || category.ArchivedAt != nil {
		return domain.RecurringBill{}, domain.ErrInvalidInput
	}
	b.ID = s.ids.New()
	b.UserID = user.ID
	b.Active = true
	b.CreatedAt = now
	b.UpdatedAt = now
	return s.repo.Create(ctx, b)
}
func (s *BillService) List(ctx context.Context, userID string, active bool) ([]domain.RecurringBill, error) {
	return s.repo.List(ctx, userID, active)
}

// SetActive stops a bill or starts it again (BILL-001). A stopped bill reserves
// nothing. Once started again it owes what was unpaid up to the day it was
// stopped and everything from today on, but nothing in between.
func (s *BillService) SetActive(ctx context.Context, user domain.User, billID string, active bool) (domain.RecurringBill, error) {
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return domain.RecurringBill{}, err
	}
	var out domain.RecurringBill
	err = s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		changed, txErr := s.repo.SetActive(txctx, user.ID, billID, active, domain.CalendarDate(now), now)
		if txErr != nil {
			return txErr
		}
		if out, txErr = s.repo.Get(txctx, user.ID, billID); txErr != nil || !changed {
			return txErr
		}
		action := "bill.stopped"
		if active {
			// It could not be paid from a deleted account.
			account, accountErr := s.accounts.GetForEntry(txctx, user.ID, out.AccountID)
			if accountErr != nil {
				return accountErr
			}
			if account.ArchivedAt != nil {
				return domain.ErrConflict
			}
			action = "bill.resumed"
		}
		return s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: user.ID, Action: action, TargetType: "bill", TargetID: billID, OccurredAt: now})
	})
	if err != nil {
		return domain.RecurringBill{}, err
	}
	return out, nil
}

type MarkBillPaidInput struct {
	BillID         string    `json:"bill_id"`
	DueDate        time.Time `json:"due_date"`
	IdempotencyKey string    `json:"-"`
	// Timezone is the user's. DueDate is an instant, and the calendar day it
	// falls on depends on the zone: midnight on the 10th in Jakarta is still
	// the 9th in UTC. When empty, DueDate's own location is used.
	Timezone string `json:"-"`
}

// MarkPaid records a bill occurrence as paid: creates an expense
// transaction against the bill's own account and category, then links a
// bill_occurrence to it. Only one payment per due date can stand, so paying the
// same one under a different idempotency key returns domain.ErrConflict
// (BILL-005). A date that is not on the bill's schedule is ErrInvalidInput:
// the payment would not count against anything the bill owes.
func (s *BillService) MarkPaid(ctx context.Context, userID string, in MarkBillPaidInput) (domain.BillOccurrence, error) {
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	if in.BillID == "" || in.DueDate.IsZero() || !validIdempotencyKey(in.IdempotencyKey) {
		return domain.BillOccurrence{}, domain.ErrInvalidInput
	}
	location := in.DueDate.Location()
	if in.Timezone != "" {
		var err error
		if location, err = time.LoadLocation(in.Timezone); err != nil {
			return domain.BillOccurrence{}, domain.ErrInvalidInput
		}
	}
	const operation = "bill.mark_paid"
	hash, err := canonicalHash(in)
	if err != nil {
		return domain.BillOccurrence{}, err
	}
	replay := func(tx domain.Transaction) (domain.BillOccurrence, error) {
		return s.repo.GetOccurrenceByTransactionID(ctx, userID, tx.ID)
	}
	due := domain.CalendarDate(in.DueDate.In(location))

	return idempotent(ctx, s.txs, s.uow, idempotencyKey{userID, operation, in.IdempotencyKey, hash}, replay, func(txctx context.Context, out *domain.BillOccurrence) error {
		bill, err := s.repo.Get(txctx, userID, in.BillID)
		if err != nil {
			return err
		}
		if !bill.Active {
			return domain.ErrConflict
		}
		if !bill.IsOccurrence(due, location) {
			return domain.ErrInvalidInput
		}
		account, err := s.accounts.GetForEntry(txctx, userID, bill.AccountID)
		if err != nil {
			return err
		}
		if account.ArchivedAt != nil {
			return domain.ErrConflict
		}
		now := s.clock.Now()
		txID := s.ids.New()
		tx := domain.Transaction{
			ID:                   txID,
			UserID:               userID,
			Type:                 domain.TransactionExpense,
			CategoryID:           bill.CategoryID,
			Amount:               bill.Amount,
			OccurredAt:           now,
			Note:                 "Bayar " + bill.Name,
			IdempotencyKey:       in.IdempotencyKey,
			IdempotencyOperation: operation,
			RequestHash:          hash,
			CreatedAt:            now,
			Entries: []domain.TransactionEntry{{
				ID:            s.ids.New(),
				TransactionID: txID,
				AccountID:     bill.AccountID,
				Direction:     domain.EntryDebit,
				Amount:        bill.Amount,
			}},
		}
		if _, err := s.txs.Create(txctx, tx); err != nil {
			return err
		}
		var addErr error
		*out, addErr = s.repo.AddOccurrence(txctx, domain.BillOccurrence{
			ID:            s.ids.New(),
			BillID:        bill.ID,
			UserID:        userID,
			DueDate:       due,
			Amount:        bill.Amount,
			TransactionID: txID,
			CreatedAt:     now,
		})
		return addErr
	})
}

type GoalService struct {
	repo     domain.GoalRepository
	accounts domain.AccountRepository
	txs      domain.TransactionRepository
	audits   domain.AuditRepository
	uow      ports.UnitOfWork
	clock    ports.Clock
	ids      ports.IDGenerator
}

func NewGoalService(repo domain.GoalRepository, accounts domain.AccountRepository, txs domain.TransactionRepository, audits domain.AuditRepository, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *GoalService {
	return &GoalService{repo: repo, accounts: accounts, txs: txs, audits: audits, uow: uow, clock: clock, ids: ids}
}

// Create adds a goal. Its commitment starts today unless another day is given.
func (s *GoalService) Create(ctx context.Context, user domain.User, g domain.SavingGoal) (domain.SavingGoal, error) {
	g.Name = strings.TrimSpace(g.Name)
	if g.Name == "" || len(g.Name) > 100 || g.TargetAmount <= 0 || g.MonthlyCommitment < 0 || g.Priority < 0 {
		return domain.SavingGoal{}, domain.ErrInvalidInput
	}
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return domain.SavingGoal{}, err
	}
	if g.CommitmentStartsOn.IsZero() {
		g.CommitmentStartsOn = now
	}
	g.CommitmentStartsOn = domain.CalendarDate(g.CommitmentStartsOn)
	g.ID = s.ids.New()
	g.UserID = user.ID
	g.Status = domain.GoalActive
	g.CreatedAt = now
	g.UpdatedAt = now
	return s.repo.Create(ctx, g)
}

func (s *GoalService) List(ctx context.Context, userID string, activeOnly bool) ([]domain.SavingGoal, error) {
	return s.repo.List(ctx, userID, activeOnly)
}

// SetStatus archives a goal or makes it active again (GOAL-001). An archived goal
// reserves nothing and keeps its contributions. Making it active returns
// ErrConflict when another goal has taken its name.
func (s *GoalService) SetStatus(ctx context.Context, userID, goalID string, status domain.GoalStatus) (domain.SavingGoal, error) {
	if status != domain.GoalActive && status != domain.GoalArchived {
		return domain.SavingGoal{}, domain.ErrInvalidInput
	}
	var out domain.SavingGoal
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		var err error
		if out, err = s.repo.Get(txctx, userID, goalID); err != nil || out.Status == status {
			return err
		}
		now := s.clock.Now()
		out.Status, out.UpdatedAt = status, now
		if out, err = s.repo.Update(txctx, out); err != nil {
			return err
		}
		action := "goal.archived"
		if status == domain.GoalActive {
			action = "goal.reactivated"
		}
		return s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: action, TargetType: "goal", TargetID: goalID, OccurredAt: now})
	})
	if err != nil {
		return domain.SavingGoal{}, err
	}
	return out, nil
}

type ContributeInput struct {
	GoalID         string       `json:"goal_id"`
	AccountID      string       `json:"account_id"`
	IdempotencyKey string       `json:"-"`
	Amount         domain.Money `json:"amount"`
	OccurredAt     time.Time    `json:"occurred_at"`
}

func (s *GoalService) Contribute(ctx context.Context, userID string, in ContributeInput) (domain.GoalContribution, error) {
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	if in.Amount <= 0 || in.GoalID == "" || in.AccountID == "" || !validIdempotencyKey(in.IdempotencyKey) {
		return domain.GoalContribution{}, domain.ErrInvalidInput
	}
	const operation = "goal.contribute"
	// Hashed before the time is filled in, or a retry would look like a new request.
	hash, err := canonicalHash(in)
	if err != nil {
		return domain.GoalContribution{}, err
	}
	if in.OccurredAt.IsZero() {
		in.OccurredAt = s.clock.Now()
	}
	replay := func(tx domain.Transaction) (domain.GoalContribution, error) {
		return s.repo.GetContributionByTransactionID(ctx, userID, tx.ID)
	}
	return idempotent(ctx, s.txs, s.uow, idempotencyKey{userID, operation, in.IdempotencyKey, hash}, replay, func(txctx context.Context, out *domain.GoalContribution) error {
		goal, err := s.repo.Get(txctx, userID, in.GoalID)
		if err != nil {
			return err
		}
		if goal.Status == domain.GoalArchived {
			return domain.ErrConflict
		}
		account, err := s.accounts.GetForEntry(txctx, userID, in.AccountID)
		if err != nil {
			return err
		}
		if account.ArchivedAt != nil {
			return domain.ErrConflict
		}
		txID := s.ids.New()
		tx := domain.Transaction{
			ID:                   txID,
			UserID:               userID,
			Type:                 domain.TransactionAdjustment,
			Amount:               in.Amount,
			OccurredAt:           in.OccurredAt,
			Note:                 "Menabung untuk " + goal.Name,
			Reason:               "debit:saving_goal_contribution",
			IdempotencyKey:       in.IdempotencyKey,
			IdempotencyOperation: operation,
			RequestHash:          hash,
			CreatedAt:            s.clock.Now(),
			Entries: []domain.TransactionEntry{{
				ID:            s.ids.New(),
				TransactionID: txID,
				AccountID:     in.AccountID,
				Direction:     domain.EntryDebit,
				Amount:        in.Amount,
			}},
		}
		if _, err := s.txs.Create(txctx, tx); err != nil {
			return err
		}
		var addErr error
		*out, addErr = s.repo.AddContribution(txctx, domain.GoalContribution{ID: s.ids.New(), GoalID: in.GoalID, UserID: userID, AccountID: in.AccountID, Amount: in.Amount, OccurredAt: in.OccurredAt, TransactionID: txID, CreatedAt: s.clock.Now()})
		return addErr
	})
}

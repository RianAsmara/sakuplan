//go:build integration

package integration_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

// The user has 1,000,000 cash and 500,000 on GoPay, which pays a bill of
// 100,000 due on the 20th. It is 5 August and payday is the 25th:
//
//	until_payday = 1,000,000 + 500,000 - 100,000 = 1,400,000
func TestPostgresMoneyDeletedAccounts(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store := postgres.NewStore(pool)
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, jakarta)
	const gopayBalance, billAmount, before = domain.Money(500_000), domain.Money(100_000), domain.Money(1_400_000)

	type world struct {
		*moneyWorld
		svc   *application.AccountService
		gopay domain.FinancialAccount
		bill  domain.RecurringBill
	}
	setup := func(t *testing.T) world {
		w := newMoneyWorld(t, store, now)
		svc := application.NewAccountService(w.accounts, w.bills, postgres.NewTransactionRepo(store), postgres.NewAuditRepo(store), store, w.clock, w.ids)
		gopay, err := svc.Create(w.ctx, w.user.ID, application.CreateAccountInput{Name: "GoPay", Type: domain.AccountEWallet, InitialBalance: gopayBalance, Spendable: true})
		if err != nil {
			t.Fatal(err)
		}
		bill, err := w.bills.Create(w.ctx, domain.RecurringBill{ID: w.ids.New(), UserID: w.user.ID, Name: "Internet", Amount: billAmount, DueDay: 20, Frequency: domain.BillMonthly, CategoryID: utilitiesCategory, AccountID: gopay.ID, Active: true, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(before)
		return world{w, svc, gopay, bill}
	}
	balance := func(w world, id string, want domain.Money) {
		w.t.Helper()
		if got, err := w.accounts.Balance(w.ctx, w.user.ID, id); err != nil || got != want {
			w.t.Errorf("balance: got %d, want %d (%v)", got, want, err)
		}
	}
	archive := func(w world, in application.ArchiveAccountInput) error {
		_, err := w.svc.Archive(w.ctx, w.user.ID, w.gopay.ID, in)
		return err
	}

	t.Run("moving the money and the bill changes no figure", func(t *testing.T) {
		w := setup(t)
		in := application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBalanceTo: w.cash.ID, MoveBillsTo: w.cash.ID}
		if err := archive(w, in); err != nil {
			t.Fatal(err)
		}
		// The answer got lost and the app sends it again.
		if err := archive(w, in); err != nil {
			t.Fatalf("repeated: %v", err)
		}
		balance(w, w.gopay.ID, 0)
		balance(w, w.cash.ID, 1_500_000)
		w.wantUntilPayday(before)
		if _, err := w.paying.MarkPaid(w.ctx, w.user.ID, application.MarkBillPaidInput{BillID: w.bill.ID, DueDate: time.Date(2026, 8, 20, 0, 0, 0, 0, jakarta), Timezone: "Asia/Jakarta", IdempotencyKey: w.ids.New()}); err != nil {
			t.Fatalf("paying the bill from its new account: %v", err)
		}
		balance(w, w.cash.ID, 1_400_000)
		w.wantUntilPayday(before)
	})

	t.Run("money left on the account is no longer liquid, and comes back", func(t *testing.T) {
		w := setup(t)
		if err := archive(w, application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBillsTo: w.cash.ID}); err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(900_000) // 1,000,000 - 100,000
		_, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.gopay.ID, CategoryID: utilitiesCategory, Amount: 1, Type: domain.TransactionExpense, IdempotencyKey: w.ids.New()})
		if !errors.Is(err, domain.ErrConflict) {
			t.Errorf("spending from a deleted account: %v, want ErrConflict", err)
		}
		for range 2 {
			if _, err := w.svc.Restore(w.ctx, w.user.ID, w.gopay.ID); err != nil {
				t.Fatal(err)
			}
		}
		balance(w, w.gopay.ID, gopayBalance)
		w.wantUntilPayday(before)
	})

	t.Run("moving to savings takes it out of the spendable money", func(t *testing.T) {
		w := setup(t)
		savings, err := w.svc.Create(w.ctx, w.user.ID, application.CreateAccountInput{Name: "Tabungan", Type: domain.AccountSavings})
		if err != nil {
			t.Fatal(err)
		}
		if err := archive(w, application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBalanceTo: savings.ID, MoveBillsTo: w.cash.ID}); err != nil {
			t.Fatal(err)
		}
		balance(w, savings.ID, gopayBalance)
		w.wantUntilPayday(900_000)
	})

	t.Run("a refused request changes nothing", func(t *testing.T) {
		w, other := setup(t), setup(t)
		for name, c := range map[string]struct {
			in   application.ArchiveAccountInput
			want error
		}{
			"the balance changed":         {application.ArchiveAccountInput{ExpectedBalance: gopayBalance - 1, MoveBalanceTo: w.cash.ID, MoveBillsTo: w.cash.ID}, domain.ErrConflict},
			"nobody pays the bill":        {application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBalanceTo: w.cash.ID}, domain.ErrConflict},
			"money to itself":             {application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBalanceTo: w.gopay.ID, MoveBillsTo: w.cash.ID}, domain.ErrInvalidInput},
			"money to somebody else":      {application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBalanceTo: other.cash.ID, MoveBillsTo: w.cash.ID}, domain.ErrNotFound},
			"bills to somebody else":      {application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBillsTo: other.cash.ID}, domain.ErrNotFound},
			"nothing to move, but asked":  {application.ArchiveAccountInput{MoveBalanceTo: w.cash.ID, MoveBillsTo: w.cash.ID}, domain.ErrInvalidInput},
			"a debt cannot be moved away": {application.ArchiveAccountInput{ExpectedBalance: -5, MoveBalanceTo: w.cash.ID, MoveBillsTo: w.cash.ID}, domain.ErrInvalidInput},
		} {
			if err := archive(w, c.in); !errors.Is(err, c.want) {
				t.Errorf("%s: %v, want %v", name, err, c.want)
			}
		}
		if _, err := w.svc.Archive(w.ctx, other.user.ID, w.gopay.ID, application.ArchiveAccountInput{ExpectedBalance: gopayBalance}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("deleting somebody else's account: %v", err)
		}
		balance(w, w.gopay.ID, gopayBalance)
		balance(w, w.cash.ID, openingBalance)
		if b, err := w.bills.Get(w.ctx, w.user.ID, w.bill.ID); err != nil || b.AccountID != w.gopay.ID {
			t.Errorf("the bill moved: %+v %v", b, err)
		}
		w.wantUntilPayday(before)
	})

	t.Run("a stopped bill waits for its account", func(t *testing.T) {
		w := setup(t)
		if _, err := w.paying.SetActive(w.ctx, w.user, w.bill.ID, false); err != nil {
			t.Fatal(err)
		}
		if err := archive(w, application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBalanceTo: w.cash.ID}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.paying.SetActive(w.ctx, w.user, w.bill.ID, true); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("starting it: %v, want ErrConflict", err)
		}
		w.wantUntilPayday(1_500_000)
		if _, err := w.svc.Restore(w.ctx, w.user.ID, w.gopay.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := w.paying.SetActive(w.ctx, w.user, w.bill.ID, true); err != nil {
			t.Errorf("starting it with the account back: %v", err)
		}
		w.wantUntilPayday(before)
	})

	t.Run("deleting and spending at the same time loses no money", func(t *testing.T) {
		for range 15 {
			w := setup(t)
			var group sync.WaitGroup
			var spendErr error
			archiveErrs := make([]error, 3)
			for i := range archiveErrs {
				group.Go(func() {
					archiveErrs[i] = archive(w, application.ArchiveAccountInput{ExpectedBalance: gopayBalance, MoveBalanceTo: w.cash.ID, MoveBillsTo: w.cash.ID})
				})
			}
			group.Go(func() {
				_, spendErr = w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.gopay.ID, CategoryID: utilitiesCategory, Amount: 50_000, Type: domain.TransactionExpense, IdempotencyKey: w.ids.New()})
			})
			group.Wait()
			// Whoever comes first wins and the other is refused.
			if spendErr == nil {
				for _, err := range archiveErrs {
					if !errors.Is(err, domain.ErrConflict) {
						t.Errorf("deleted with a balance the user did not see: %v", err)
					}
				}
				balance(w, w.gopay.ID, 450_000)
				balance(w, w.cash.ID, openingBalance)
				w.wantUntilPayday(1_350_000)
				continue
			}
			if !errors.Is(spendErr, domain.ErrConflict) || errors.Join(archiveErrs...) != nil {
				t.Errorf("spend: %v, delete: %v", spendErr, archiveErrs)
			}
			balance(w, w.gopay.ID, 0)
			balance(w, w.cash.ID, 1_500_000)
			w.wantUntilPayday(before)
		}
	})

	t.Run("an edit counts as entered that way from the start", func(t *testing.T) {
		w := setup(t)
		edit := func(kind domain.AccountType, opening domain.Money, spendable bool) error {
			_, err := w.svc.Update(w.ctx, w.user.ID, w.gopay.ID, application.UpdateAccountInput{Name: " GoPay Rian ", Type: kind, InitialBalance: opening, Spendable: spendable})
			return err
		}
		if _, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.gopay.ID, CategoryID: utilitiesCategory, Amount: 50_000, Type: domain.TransactionExpense, IdempotencyKey: w.ids.New()}); err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(1_350_000)
		if err := edit(domain.AccountEWallet, 750_000, true); err != nil {
			t.Fatal(err)
		}
		balance(w, w.gopay.ID, 700_000) // 750,000 - 50,000
		w.wantUntilPayday(1_600_000)    // 1,350,000 + 250,000
		if a, err := w.accounts.Get(w.ctx, w.user.ID, w.gopay.ID); err != nil || a.Name != "GoPay Rian" || a.InitialBalance != 750_000 {
			t.Errorf("saved %+v, %v", a, err)
		}

		// 200,000 of a commitment of 300,000 comes from GoPay, so 100,000 is still reserved.
		goal := w.goal(300_000)
		if _, err := w.saving.Contribute(w.ctx, w.user.ID, application.ContributeInput{GoalID: goal.ID, AccountID: w.gopay.ID, Amount: 200_000, IdempotencyKey: w.ids.New()}); err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(1_300_000) // 1,000,000 + 500,000 - 100,000 - 100,000
		// As a savings account it is not liquid and its contribution no longer counts.
		if err := edit(domain.AccountSavings, 750_000, false); err != nil {
			t.Fatal(err)
		}
		w.wantUntilPayday(600_000) // 1,000,000 - 100,000 - 300,000

		if err := edit(domain.AccountSavings, -1, false); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("opening balance below zero: %v", err)
		}
		if _, err := w.svc.Update(w.ctx, w.ids.New(), w.gopay.ID, application.UpdateAccountInput{Name: "x", Type: domain.AccountCash}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("editing somebody else's account: %v", err)
		}
		if err := archive(w, application.ArchiveAccountInput{ExpectedBalance: 500_000, MoveBillsTo: w.cash.ID}); err != nil {
			t.Fatal(err)
		}
		if err := edit(domain.AccountSavings, 1, false); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("editing a deleted account: %v, want ErrConflict", err)
		}
	})

	t.Run("reports keep the history and count no income or expense", func(t *testing.T) {
		w := setup(t)
		if _, err := w.txs.Create(w.ctx, w.user.ID, application.CreateTransactionInput{AccountID: w.gopay.ID, CategoryID: utilitiesCategory, Amount: 50_000, Type: domain.TransactionExpense, IdempotencyKey: w.ids.New()}); err != nil {
			t.Fatal(err)
		}
		if err := archive(w, application.ArchiveAccountInput{ExpectedBalance: 450_000, MoveBalanceTo: w.cash.ID, MoveBillsTo: w.cash.ID}); err != nil {
			t.Fatal(err)
		}
		report, err := w.reporting.CashFlow(w.ctx, w.user, application.CashFlowInput{Start: now.AddDate(0, 0, -1), End: now.AddDate(0, 0, 1), GroupBy: "day"})
		if err != nil {
			t.Fatal(err)
		}
		if report.Income != 0 || report.Expenses != 50_000 {
			t.Errorf("report: income %d, expense %d, want 0 and 50,000", report.Income, report.Expenses)
		}
	})
}

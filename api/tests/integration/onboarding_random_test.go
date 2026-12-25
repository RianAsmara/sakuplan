//go:build integration

package integration_test

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

// Any plan shows what home shows afterwards, on the day itself and on the next
// payday. The expected sums are counted day by day, without the schedule code.
func TestPostgresMoneyOnboardingRandom(t *testing.T) {
	pool, cleanup := startPostgresPool(t)
	defer cleanup()
	store := postgres.NewStore(pool)
	jakarta, _ := time.LoadLocation("Asia/Jakarta")
	isDay := func(d time.Time, n int) bool {
		last := d.AddDate(0, 0, 1).Month() != d.Month()
		return d.Day() == n || (last && n > d.Day())
	}
	const c = "00000000-0000-4000-8000-000000000"
	plans, noFirst, short := 0, 0, 0
	for seed := range uint64(150) {
		rng := rand.New(rand.NewPCG(seed, 99)) //nolint:gosec // a fixed seed makes a failure reproducible
		amt := func(n int64) domain.Money { return domain.Money(1 + rng.Int64N(n)) }
		today := time.Date(2026, 1, 1+rng.IntN(800), 0, 0, 0, 0, time.UTC)
		payday := []int{1, 25, 28, 29, 30, 31}[rng.IntN(6)]
		for seed%3 == 0 && !isDay(today, payday) {
			today = today.AddDate(0, 0, 1)
		}
		at := func(d time.Time) time.Time { return time.Date(d.Year(), d.Month(), d.Day(), 9, 0, 0, 0, jakarta) }
		w := newMoneyWorld(t, store, at(today))
		income, target := amt(12_000_000), domain.Money(50_000_000)
		a := application.OnboardingAnswers{Payday: payday, Income: &income, Savings: amt(400_000), SavingGoal: &application.OnboardingGoal{Name: "Tabungan", TargetAmount: &target}, Bills: []application.OnboardingBill{}, Living: []application.OnboardingLiving{{Name: "Hidup", CategoryID: c + "101", Amount: amt(4_000_000)}}}
		for i := range rng.IntN(4) {
			first := today.AddDate(0, 0, rng.IntN(75)-45)
			due := first.Day()
			if first.AddDate(0, 0, 1).Month() != first.Month() {
				due = 31
			}
			a.Bills = append(a.Bills, application.OnboardingBill{Name: "b", Amount: amt(1_500_000), DueDay: due, CategoryID: c + "104", Account: w.cash.ID, FirstDueDate: first.Format(time.DateOnly)})
			a.LargeCosts = append(a.LargeCosts, application.OnboardingCost{Name: string(rune('p' + i)), Amount: amt(4_000_000), Date: today.AddDate(0, 0, rng.IntN(250)).Format(time.DateOnly)})
		}
		due := func(from, to time.Time) (sum domain.Money) {
			for _, b := range a.Bills {
				f, _ := time.Parse(time.DateOnly, b.FirstDueDate)
				for d := f; !d.After(to); d = d.AddDate(0, 0, 1) {
					if isDay(d, b.DueDay) && !d.Before(from) {
						sum += b.Amount
					}
				}
			}
			return
		}
		svc := application.NewOnboardingService(w.users, w.accounts, postgres.NewCategoryRepo(store), w.budgets, w.bills, w.goals, postgres.NewAuditRepo(store), application.NewAccountService(w.accounts, w.bills, postgres.NewTransactionRepo(store), postgres.NewAuditRepo(store), store, w.clock, w.ids), w.paying, w.saving, store, w.clock, w.ids)
		p, err := svc.Preview(w.ctx, w.user.ID, a)
		if err != nil {
			t.Fatal(seed, err)
		}
		if w.user, err = svc.Apply(w.ctx, w.user.ID, application.ApplyOnboardingInput{Answers: a, PreviewID: p.PreviewID, AcknowledgeShortfall: true, IdempotencyKey: "onboarding-1"}); err != nil {
			t.Fatal(seed, err)
		}
		plans++
		next := today.AddDate(0, 0, 1)
		for !isDay(next, payday) {
			next = next.AddDate(0, 0, 1)
		}
		liquid := openingBalance
		var firstDated domain.Money
		if p.First != nil {
			if p.First.Bills != due(time.Time{}, next.AddDate(0, 0, -1)) {
				t.Errorf("seed %d first bills %d", seed, p.First.Bills)
			}
			firstDated = p.First.Dated
			w.wantUntilPayday(liquid - due(time.Time{}, next) - firstDated - p.First.Reserve)
			if p.Full.Start != next.Format(time.DateOnly) {
				t.Errorf("seed %d full starts %s", seed, p.Full.Start)
			}
			today = next
			next = next.AddDate(0, 0, 1)
			for !isDay(next, payday) {
				next = next.AddDate(0, 0, 1)
			}
		} else {
			noFirst++
		}
		if p.Full.Shortfall > 0 {
			short++
		}
		if p.Full.End != next.AddDate(0, 0, -1).Format(time.DateOnly) {
			t.Errorf("seed %d full ends %s, next payday %s", seed, p.Full.End, next)
		}
		w.now, w.clock.now = at(today), at(today)
		w.income(income)
		w.wantUntilPayday(liquid + income - due(time.Time{}, next) - firstDated - p.Full.Dated - p.Full.Savings - p.Full.Reserve)
	}
	t.Logf("%d plans, %d on payday, %d short", plans, noFirst, short)
}

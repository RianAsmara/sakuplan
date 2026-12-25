package application_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

const (
	foodCat       = "00000000-0000-4000-8000-000000000101"
	transportCat  = "00000000-0000-4000-8000-000000000102"
	billCat       = "00000000-0000-4000-8000-000000000103"
	childCat      = "00000000-0000-4000-8000-000000000108"
	familyCat     = "00000000-0000-4000-8000-000000000109"
	instalmentCat = "00000000-0000-4000-8000-000000000110"
)

type onboardingFixture struct {
	users    *testkit.Users
	accounts *testkit.Accounts
	bills    *testkit.Bills
	goals    *testkit.Goals
	budgets  *testkit.Budgets
	svc      *application.OnboardingService
}

// newOnboarding is 09:00 in Jakarta on the given date.
func newOnboarding(t *testing.T, date string) *onboardingFixture {
	t.Helper()
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		t.Fatal(err)
	}
	clock, ids, audits, uow := testkit.Clock{Time: day.Add(2 * time.Hour)}, &testkit.IDs{}, &testkit.Audits{}, testkit.UOW{}
	f := &onboardingFixture{users: testkit.NewUsers(), accounts: testkit.NewAccounts(), bills: &testkit.Bills{}, goals: testkit.NewGoals(), budgets: testkit.NewBudgets()}
	categories, txs := testkit.NewCategories(), testkit.NewTransactions(f.accounts)
	for _, id := range []string{foodCat, transportCat, billCat, childCat, familyCat, instalmentCat} {
		categories.ByID[id] = domain.Category{ID: id, Kind: domain.CategoryExpense, IsDefault: true}
	}
	f.users.ByID["u1"] = domain.User{ID: "u1", Status: domain.UserStatusActive, Currency: "IDR", Timezone: "Asia/Jakarta", Payday: 25, Onboarding: domain.OnboardingState{Status: domain.OnboardingPending}}
	f.svc = application.NewOnboardingService(f.users, f.accounts, categories, f.budgets, f.bills, f.goals, audits,
		application.NewAccountService(f.accounts, f.bills, txs, audits, uow, clock, ids),
		application.NewBillService(f.bills, f.accounts, categories, txs, audits, uow, clock, ids),
		application.NewGoalService(f.goals, f.accounts, txs, audits, uow, clock, ids), uow, clock, ids)
	return f
}

func rp(v domain.Money) *domain.Money { return &v }

// family is the worked example of the design: payday 25, salary 8,000,000,
// 400,000 in cash, school entry 3,000,000 on 1 July.
func family() application.OnboardingAnswers {
	return application.OnboardingAnswers{
		Payday: 25, Income: rp(8_000_000),
		Accounts: []application.OnboardingAccount{{Ref: "a", Name: "Dompet", Type: domain.AccountCash, Balance: 400_000, Spendable: true}},
		Bills: []application.OnboardingBill{
			{Name: "Kontrakan", Amount: 2_000_000, DueDay: 1, CategoryID: billCat, Account: "a", FirstDueDate: "2027-01-01"},
			{Name: "Motor", Amount: 900_000, DueDay: 5, CategoryID: instalmentCat, Account: "a", FirstDueDate: "2027-01-05"},
			{Name: "Orang tua", Amount: 500_000, DueDay: 10, CategoryID: familyCat, Account: "a", FirstDueDate: "2027-01-10"},
		},
		Living: []application.OnboardingLiving{
			{Name: "Makan dan transport", CategoryID: foodCat, Amount: 2_400_000},
			{Name: "Anak", CategoryID: childCat, Amount: 1_000_000},
		},
		SavingGoal: &application.OnboardingGoal{Name: "Dana darurat"},
		LargeCosts: []application.OnboardingCost{{Name: "Sekolah", Amount: 3_000_000, Date: "2027-07-01"}},
		Savings:    300_000,
	}
}

// want lists every amount of a period. Income + short always equals the rest.
type want struct {
	start, end                                                                         string
	income, carried, bills, living, reserve, goals, dated, savings, unallocated, short domain.Money
}

func checkPart(t *testing.T, name string, p *application.PlanPart, w *want) {
	t.Helper()
	if p == nil || w == nil {
		if (p == nil) != (w == nil) {
			t.Fatalf("%s: got %+v, want %+v", name, p, w)
		}
		return
	}
	got := want{p.Start, p.End, p.Income, p.Carried, p.Bills, p.Living, p.Reserve, p.ExistingGoals, p.Dated, p.Savings, p.Unallocated, p.Shortfall}
	if got != *w {
		t.Errorf("%s:\n got %+v\nwant %+v", name, got, *w)
	}
	if in, out := p.Income+p.Shortfall, p.Carried+p.Bills+p.Living+p.Reserve+p.ExistingGoals+p.Dated+p.Savings+p.Unallocated; in != out {
		t.Errorf("%s: %d comes in and %d is planned", name, in, out)
	}
}

// Every figure is worked out by hand from the design, with the sum next to it.
func TestOnboardingPlans(t *testing.T) {
	const (
		dec24 = "2026-12-24"
		dec25 = "2026-12-25"
		jan24 = "2027-01-24"
	)
	living := func(amount domain.Money) []application.OnboardingLiving {
		return []application.OnboardingLiving{{Name: "Hidup", CategoryID: foodCat, Amount: amount}}
	}
	rent := func(amount domain.Money, day int, first string) application.OnboardingBill {
		return application.OnboardingBill{Name: "Kos", Amount: amount, DueDay: day, CategoryID: billCat, Account: "a", FirstDueDate: first}
	}
	cash := func(amount domain.Money) []application.OnboardingAccount {
		return []application.OnboardingAccount{{Ref: "a", Name: "Dompet", Type: domain.AccountCash, Balance: amount, Spendable: true}}
	}
	cases := []struct {
		name, today string
		change      func(*application.OnboardingAnswers)
		first, full *want
		most, extra domain.Money
		warnings    []string
	}{
		// 1 of 30 days: 2,400,000/30 = 80,000 and 1,000,000/30 = 33,333.3 -> 33,334.
		// 3,000,000 over 25 Dec..25 Jun = 7 paydays: 428,571.4 -> 428,572.
		{"family with a school child", dec24, func(*application.OnboardingAnswers) {},
			&want{dec24, dec24, 400_000, 0, 0, 113_334, 20_000, 0, 0, 0, 266_666, 0},
			&want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 428_572, 300_000, 71_428, 0}, 371_428, 0, nil},
		// 2,602,441 - 1,150,000 - 2,300,000 = -847,559. Days: 2,300,000/30 = 76,666.7.
		{"four people below their needs", dec24, func(a *application.OnboardingAnswers) {
			a.Income, a.Bills, a.Living, a.Savings = rp(2_602_441), []application.OnboardingBill{rent(1_150_000, 1, "2027-01-01")}, living(2_300_000), 0
		},
			&want{dec24, dec24, 400_000, 0, 0, 76_667, 20_000, 0, 0, 0, 303_333, 0},
			&want{dec25, jan24, 2_602_441, 0, 1_150_000, 2_300_000, 0, 0, 0, 0, 0, 847_559}, 0, 0, []string{"SHORTFALL", "LARGE_COSTS_POSTPONED"}},
		// 5,000,000 - 1,000,000 - 2,000,000 = 2,000,000; reserve 250,000.
		{"single, nothing saved yet", dec24, func(a *application.OnboardingAnswers) {
			a.Income, a.Bills, a.Living, a.Savings, a.LargeCosts = rp(5_000_000), []application.OnboardingBill{rent(1_000_000, 1, "2027-01-01")}, living(2_000_000), 0, nil
		},
			&want{dec24, dec24, 400_000, 0, 0, 66_667, 20_000, 0, 0, 0, 313_333, 0},
			&want{dec25, jan24, 5_000_000, 0, 1_000_000, 2_000_000, 250_000, 0, 0, 0, 1_750_000, 0}, 1_750_000, 0, nil},
		// 10 Dec: 15 of the 30 days from 25 Nov. Rent of November and December is
		// open: 2 x 1,000,000. 1,500,000 - 2,000,000 - 1,000,000 = -1,500,000,
		// which the salary has to make up: 5,000,000 - 1,000,000 - 2,000,000 - 1,500,000 = 500,000.
		{"rent overdue before payday", "2026-12-10", func(a *application.OnboardingAnswers) {
			a.Accounts, a.Income, a.Bills, a.Living, a.Savings, a.LargeCosts = cash(1_500_000), rp(5_000_000), []application.OnboardingBill{rent(1_000_000, 5, "2026-11-05")}, living(2_000_000), 0, nil
		},
			&want{"2026-12-10", dec24, 1_500_000, 0, 2_000_000, 1_000_000, 0, 0, 0, 0, 0, 1_500_000},
			&want{dec25, jan24, 5_000_000, 1_500_000, 1_000_000, 2_000_000, 250_000, 0, 0, 0, 250_000, 0}, 250_000, 0, []string{"SHORTFALL_BEFORE_PAYDAY"}},
		// On payday, salary in: 8,400,000 in hand, 8,000,000 of it is the salary.
		{"on payday with the salary in", dec25, func(a *application.OnboardingAnswers) {
			a.Accounts, a.IncomeReceived = cash(8_400_000), true
		},
			nil, &want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 428_572, 300_000, 71_428, 0}, 371_428, 400_000, nil},
		{"on payday with the salary still to come", dec25, func(a *application.OnboardingAnswers) {},
			nil, &want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 428_572, 300_000, 71_428, 0}, 371_428, 400_000, nil},
		// Part of the salary is spent: 6,500,000 left for 6,800,000 of needs.
		{"on payday with some of it gone", dec25, func(a *application.OnboardingAnswers) {
			a.Accounts, a.IncomeReceived, a.Savings = cash(6_500_000), true, 0
		},
			nil, &want{dec25, jan24, 6_500_000, 0, 3_400_000, 3_400_000, 0, 0, 0, 0, 0, 300_000}, 0, 0, []string{"SHORTFALL", "LARGE_COSTS_POSTPONED"}},
		// Money from before covers the 500,000 that the salary misses, no more.
		{"on payday older money covers a shortfall", dec25, func(a *application.OnboardingAnswers) {
			a.Accounts, a.Income, a.IncomeReceived, a.Savings, a.LargeCosts = cash(7_300_000), rp(6_300_000), true, 0, nil
		},
			nil, &want{dec25, jan24, 6_800_000, 0, 3_400_000, 3_400_000, 0, 0, 0, 0, 0, 0}, 0, 500_000, nil},
		// Nobody else counts what is overdue on payday: 5 Nov, 5 Dec and 5 Jan.
		{"on payday with overdue rent", dec25, func(a *application.OnboardingAnswers) {
			a.Bills, a.Savings, a.LargeCosts = []application.OnboardingBill{rent(1_000_000, 5, "2026-11-05")}, 0, nil
		},
			nil, &want{dec25, jan24, 8_000_000, 0, 3_000_000, 3_400_000, 400_000, 0, 0, 0, 1_200_000, 0}, 1_200_000, 400_000, nil},
		// Income varies: the lowest month, and only the money in hand before payday.
		{"income varies", dec24, func(a *application.OnboardingAnswers) {
			a.IncomeVaries, a.Income, a.Bills, a.Living, a.Savings, a.LargeCosts = true, rp(3_000_000), []application.OnboardingBill{}, living(2_100_000), 0, nil
		},
			&want{dec24, dec24, 400_000, 0, 0, 70_000, 20_000, 0, 0, 0, 310_000, 0},
			&want{dec25, jan24, 3_000_000, 0, 0, 2_100_000, 150_000, 0, 0, 0, 750_000, 0}, 750_000, 0, []string{"FUTURE_INCOME_NOT_COUNTED"}},
		// 100,000 for a cost on 24 Dec, in full; 400,000 - 113,334 - 100,000 = 186,666.
		{"a cost before payday", dec24, func(a *application.OnboardingAnswers) {
			a.LargeCosts = []application.OnboardingCost{{Name: "Kado", Amount: 100_000, Date: dec24}}
		},
			&want{dec24, dec24, 400_000, 0, 0, 113_334, 20_000, 0, 100_000, 0, 166_666, 0},
			&want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 0, 300_000, 500_000, 0}, 800_000, 0, nil},
		// 800,000 is left after the reserve. 700,000 on 1 January fits; the
		// 428,572 for July is the later one and waits.
		{"the later cost waits", dec24, func(a *application.OnboardingAnswers) {
			a.LargeCosts, a.Savings = append(a.LargeCosts, application.OnboardingCost{Name: "Servis", Amount: 700_000, Date: "2027-01-01"}), 0
		},
			&want{dec24, dec24, 400_000, 0, 0, 113_334, 20_000, 0, 0, 0, 266_666, 0},
			&want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 700_000, 0, 100_000, 0}, 100_000, 0, []string{"LARGE_COSTS_POSTPONED"}},
		// Payday 31 on 30 January: the part is 1 of the 31 days from 31 December.
		// The cycle is 31 January..27 February and has no 30th or 28th, but the
		// rent due on the 30th still counts once: 28 February is a day later.
		{"payday 31 and a cycle without the due day", "2027-01-30", func(a *application.OnboardingAnswers) {
			a.Payday, a.Bills, a.Living, a.Savings, a.LargeCosts = 31, []application.OnboardingBill{rent(1_000_000, 30, "2027-01-30")}, living(3_100_000), 0, nil
			a.Accounts = cash(2_000_000)
		},
			&want{"2027-01-30", "2027-01-30", 2_000_000, 0, 1_000_000, 100_000, 100_000, 0, 0, 0, 800_000, 0},
			&want{"2027-01-31", "2027-02-27", 8_000_000, 0, 1_000_000, 3_100_000, 400_000, 0, 0, 0, 3_500_000, 0}, 3_500_000, 0, nil},
		// No payday known: the calendar month. 24..31 December is 8 of 31 days.
		{"no payday known", dec24, func(a *application.OnboardingAnswers) {
			a.Payday, a.Bills, a.Living, a.Savings, a.LargeCosts = 1, []application.OnboardingBill{}, living(3_100_000), 0, nil
			a.Accounts = cash(1_000_000)
		},
			&want{dec24, "2026-12-31", 1_000_000, 0, 0, 800_000, 50_000, 0, 0, 0, 150_000, 0},
			&want{"2027-01-01", "2027-01-31", 8_000_000, 0, 0, 3_100_000, 400_000, 0, 0, 0, 4_500_000, 0}, 4_500_000, 0, nil},
		// The salary comes on the 23rd, but the cycle still starts on the payday:
		// 22..24 December is 3 of 30 days, 240,000 + 100,000.
		{"the salary comes early", "2026-12-22", func(a *application.OnboardingAnswers) {
			a.NextIncomeOn, a.Savings, a.LargeCosts = "2026-12-23", 0, nil
		},
			&want{"2026-12-22", dec24, 400_000, 0, 0, 340_000, 20_000, 0, 0, 0, 40_000, 0},
			&want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 0, 0, 800_000, 0}, 800_000, 0, nil},
		// The salary comes on the 28th: 3 of the 31 days from 25 December first.
		// 2,400,000*3/31 = 232,258.1 and 1,000,000*3/31 = 96,774.2, each rounded up.
		{"the salary is late", dec25, func(a *application.OnboardingAnswers) {
			a.NextIncomeOn, a.Savings, a.LargeCosts = "2026-12-28", 0, nil
		},
			&want{dec25, "2026-12-27", 400_000, 0, 0, 329_034, 20_000, 0, 0, 0, 50_966, 0},
			&want{"2026-12-28", jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 0, 0, 800_000, 0}, 800_000, 0, nil},
		// The December salary came on the 23rd and is in the 8,400,000. Nothing
		// else comes until 25 January, so living costs are a month and a day:
		// 3,400,000 + 113,334. 8,000,000 - 3,400,000 - 3,513,334 - 400,000 = 686,666.
		{"the salary is already in", dec24, func(a *application.OnboardingAnswers) {
			a.Accounts, a.IncomeReceived, a.Savings, a.LargeCosts = cash(8_400_000), true, 0, nil
		},
			nil, &want{dec24, jan24, 8_000_000, 0, 3_400_000, 3_513_334, 400_000, 0, 0, 0, 686_666, 0}, 686_666, 400_000, []string{"SALARY_ALREADY_IN"}},
		// Rent due on 26 December is paid before the money comes on the 28th. The
		// next one, 26 January, belongs to the cycle after this.
		{"a late salary charges the rent once", dec25, func(a *application.OnboardingAnswers) {
			a.NextIncomeOn, a.Savings, a.LargeCosts = "2026-12-28", 0, nil
			a.Accounts, a.Bills, a.Living = cash(2_000_000), []application.OnboardingBill{rent(1_000_000, 26, "2026-12-26")}, living(3_100_000)
		},
			&want{dec25, "2026-12-27", 2_000_000, 0, 1_000_000, 300_000, 100_000, 0, 0, 0, 600_000, 0},
			&want{"2026-12-28", jan24, 8_000_000, 0, 0, 3_100_000, 400_000, 0, 0, 0, 4_500_000, 0}, 4_500_000, 0, nil},
		// 900,000 on 1 January cannot wait. 1,200,000 - 900,000 leaves 300,000,
		// less than the full reserve, and nothing to save.
		{"a cost within the cycle comes before the reserve", dec25, func(a *application.OnboardingAnswers) {
			a.LargeCosts, a.Savings = []application.OnboardingCost{{Name: "Servis", Amount: 900_000, Date: "2027-01-01"}}, 0
		},
			nil, &want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 300_000, 0, 900_000, 0, 0, 0}, 0, 400_000, nil},
		// 1,700,000 - 1,200,000 - 400,000 of older money = 100,000 short.
		{"a cost within the cycle that does not fit", dec25, func(a *application.OnboardingAnswers) {
			a.LargeCosts, a.Savings = []application.OnboardingCost{{Name: "Servis", Amount: 1_700_000, Date: "2027-01-01"}}, 0
		},
			nil, &want{dec25, jan24, 8_400_000, 0, 3_400_000, 3_400_000, 0, 0, 1_700_000, 0, 0, 100_000}, 0, 0, []string{"SHORTFALL"}},
		// 26 December..24 January is 30 of 31 days: 2,322,581 + 967,742 =
		// 3,290,323. 8,400,000 - 3,400,000 - 3,290,323 - 420,000 = 1,289,677 left.
		// School on 1 February: 1,200,000 - 3,000,000 = 1,800,000 short.
		{"money left before payday is only offered", "2026-12-26", func(a *application.OnboardingAnswers) {
			a.Accounts, a.Savings, a.LargeCosts[0].Date = cash(8_400_000), 0, "2027-02-01"
		},
			&want{"2026-12-26", jan24, 8_400_000, 0, 3_400_000, 3_290_323, 420_000, 0, 0, 0, 1_289_677, 0},
			&want{"2027-01-25", "2027-02-24", 8_000_000, 0, 3_400_000, 3_400_000, 0, 0, 3_000_000, 0, 0, 1_800_000}, 0, 0, []string{"SHORTFALL"}},
		// 3,000,000 - 1,289,677 = 1,710,323, so 510,323 short.
		{"money left before payday goes to a cost that cannot wait", "2026-12-26", func(a *application.OnboardingAnswers) {
			a.Accounts, a.Savings, a.LargeCosts[0].Date, a.UseLeftover = cash(8_400_000), 0, "2027-02-01", true
		},
			&want{"2026-12-26", jan24, 8_400_000, 0, 3_400_000, 3_290_323, 420_000, 0, 1_289_677, 0, 0, 0},
			&want{"2027-01-25", "2027-02-24", 8_000_000, 0, 3_400_000, 3_400_000, 0, 0, 1_710_323, 0, 0, 510_323}, 0, 0, []string{"SHORTFALL"}},
		// On 1 April there are three paydays: 1,000,000 each does not fit in
		// 800,000, but 1,710,323 / 3 = 570,107.7 -> 570,108 does.
		{"money left before payday makes a later cost fit", "2026-12-26", func(a *application.OnboardingAnswers) {
			a.Accounts, a.Savings, a.LargeCosts[0].Date, a.UseLeftover = cash(8_400_000), 0, "2027-04-01", true
		},
			&want{"2026-12-26", jan24, 8_400_000, 0, 3_400_000, 3_290_323, 420_000, 0, 1_289_677, 0, 0, 0},
			&want{"2027-01-25", "2027-02-24", 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 570_108, 0, 229_892, 0}, 229_892, 0, nil},
		// 10..24 December is 15 of 30 days: 1,300,000 - 1,000,000 = 300,000 short,
		// but what is earned until then is not counted, so January starts at 0.
		{"varying income carries nothing over", "2026-12-10", func(a *application.OnboardingAnswers) {
			a.Accounts, a.Income, a.IncomeVaries, a.Savings, a.LargeCosts = cash(1_000_000), rp(3_000_000), true, 0, nil
			a.Bills, a.Living = []application.OnboardingBill{}, living(2_600_000)
		},
			&want{"2026-12-10", dec24, 1_000_000, 0, 0, 1_300_000, 0, 0, 0, 0, 0, 300_000},
			&want{dec25, jan24, 3_000_000, 0, 0, 2_600_000, 150_000, 0, 0, 0, 250_000, 0}, 250_000, 0, []string{"FUTURE_INCOME_NOT_COUNTED"}},
		{"more savings than fit", dec24, func(a *application.OnboardingAnswers) { a.Savings = 371_429 },
			&want{dec24, dec24, 400_000, 0, 0, 113_334, 20_000, 0, 0, 0, 266_666, 0},
			&want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 400_000, 0, 428_572, 371_428, 0, 0}, 371_428, 0, []string{"SAVINGS_LOWERED"}},
		{"the user lowers the reserve", dec24, func(a *application.OnboardingAnswers) { a.Reserve = rp(100_000) },
			&want{dec24, dec24, 400_000, 0, 0, 113_334, 20_000, 0, 0, 0, 266_666, 0},
			&want{dec25, jan24, 8_000_000, 0, 3_400_000, 3_400_000, 100_000, 0, 428_572, 300_000, 371_428, 0}, 671_428, 0, nil},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			answers := family()
			tt.change(&answers)
			got, err := newOnboarding(t, tt.today).svc.Preview(context.Background(), "u1", answers)
			if err != nil {
				t.Fatal(err)
			}
			checkPart(t, "before payday", got.First, tt.first)
			checkPart(t, "full cycle", got.Full, tt.full)
			if got.MostSavings != tt.most || got.ExtraMoney != tt.extra {
				t.Errorf("most savings %d, want %d; extra money %d, want %d", got.MostSavings, tt.most, got.ExtraMoney, tt.extra)
			}
			if !slices.Equal(got.Warnings, tt.warnings) && len(got.Warnings)+len(tt.warnings) > 0 {
				t.Errorf("warnings %v, want %v", got.Warnings, tt.warnings)
			}
		})
	}
}

func TestOnboardingWarnsAboutInstalmentsAtTheLimits(t *testing.T) {
	for amount, want := range map[domain.Money]string{
		2_400_000: "", // 30% of 8,000,000 exactly
		2_400_001: "INSTALMENTS_HIGH",
		3_199_999: "INSTALMENTS_HIGH",
		3_200_000: "INSTALMENTS_VERY_HIGH", // 40% exactly
	} {
		answers := family()
		answers.Bills, answers.LargeCosts, answers.Savings = answers.Bills[1:2], nil, 0
		answers.Bills[0].Amount = amount
		got, err := newOnboarding(t, "2026-12-24").svc.Preview(context.Background(), "u1", answers)
		if err != nil {
			t.Fatal(err)
		}
		if got.Instalments != amount || (want == "" && len(got.Warnings) != 0) || (want != "" && !slices.Equal(got.Warnings, []string{want})) {
			t.Errorf("%d: got %d %v, want %q", amount, got.Instalments, got.Warnings, want)
		}
	}
}

func TestOnboardingUnansweredNeverMakesMoneyAvailable(t *testing.T) {
	for name, change := range map[string]func(*application.OnboardingAnswers){
		"income":      func(a *application.OnboardingAnswers) { a.Income = nil },
		"bills":       func(a *application.OnboardingAnswers) { a.Bills = nil },
		"bills, all":  func(a *application.OnboardingAnswers) { a.Bills, a.BillsUnsure = nil, true },
		"bills, some": func(a *application.OnboardingAnswers) { a.BillsUnsure = true },
		"living":      func(a *application.OnboardingAnswers) { a.Living = nil },
		"accounts":    func(a *application.OnboardingAnswers) { a.Accounts, a.Bills = nil, []application.OnboardingBill{} },
	} {
		answers := family()
		change(&answers)
		missing, _, _ := strings.Cut(name, ",")
		got, err := newOnboarding(t, "2026-12-24").svc.Preview(context.Background(), "u1", answers)
		if err != nil {
			t.Fatal(missing, err)
		}
		if !slices.Equal(got.Missing, []string{missing}) || got.First != nil || got.Full != nil || got.MostSavings != 0 {
			t.Errorf("%s: %+v", missing, got)
		}
	}
	got, err := newOnboarding(t, "2026-12-24").svc.Preview(context.Background(), "u1", application.OnboardingAnswers{Payday: 1})
	if err != nil || len(got.Missing) != 4 {
		t.Fatalf("everything skipped: %+v, %v", got, err)
	}
}

func TestOnboardingRefusesBadAnswers(t *testing.T) {
	for name, change := range map[string]func(*application.OnboardingAnswers){
		"payday 0":              func(a *application.OnboardingAnswers) { a.Payday = 0 },
		"negative income":       func(a *application.OnboardingAnswers) { a.Income = rp(-1) },
		"huge income":           func(a *application.OnboardingAnswers) { a.Income = rp(1 << 62) },
		"negative savings":      func(a *application.OnboardingAnswers) { a.Savings = -1 },
		"negative reserve":      func(a *application.OnboardingAnswers) { a.Reserve = rp(-1) },
		"income far off payday": func(a *application.OnboardingAnswers) { a.NextIncomeOn = "2027-01-08" },
		"income in the past":    func(a *application.OnboardingAnswers) { a.NextIncomeOn = "2026-12-23" },
		"bill without account":  func(a *application.OnboardingAnswers) { a.Bills[0].Account = "b" },
		"bill on another day":   func(a *application.OnboardingAnswers) { a.Bills[0].FirstDueDate = "2027-01-02" },
		"unknown category":      func(a *application.OnboardingAnswers) { a.Living[0].CategoryID = "x" },
		"cost in the past":      func(a *application.OnboardingAnswers) { a.LargeCosts[0].Date = "2026-12-23" },
		"savings for nothing":   func(a *application.OnboardingAnswers) { a.SavingGoal = nil },
		"nameless cost":         func(a *application.OnboardingAnswers) { a.LargeCosts[0].Name = " " },
		"free cost":             func(a *application.OnboardingAnswers) { a.LargeCosts[0].Amount = 0 },
	} {
		answers := family()
		change(&answers)
		if _, err := newOnboarding(t, "2026-12-24").svc.Preview(context.Background(), "u1", answers); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	twice := family()
	twice.SavingGoal.Name = " sekolah "
	if _, err := newOnboarding(t, "2026-12-24").svc.Preview(context.Background(), "u1", twice); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("the same name twice: got %v", err)
	}
}

// Random answers: what must hold for any plan, and what is stored is what was
// shown.
func TestOnboardingPropertiesOfAnyPlan(t *testing.T) {
	ctx := context.Background()
	for seed := range uint64(1500) {
		rng := rand.New(rand.NewPCG(seed, 7)) //nolint:gosec // a fixed seed makes a failure reproducible
		amount := func(most int64) domain.Money { return domain.Money(rng.Int64N(most + 1)) }
		today := time.Date(2026, 1, 1+rng.IntN(400), 0, 0, 0, 0, time.UTC)
		f := newOnboarding(t, today.Format(time.DateOnly))
		answers := application.OnboardingAnswers{
			Payday: 1 + rng.IntN(31), Income: rp(amount(12_000_000)), IncomeReceived: rng.IntN(2) == 0, Savings: amount(500_000), SavingGoal: &application.OnboardingGoal{Name: "Tabungan", TargetAmount: rp(5_000_000)},
			Accounts: []application.OnboardingAccount{{Ref: "a", Name: "Dompet", Type: domain.AccountCash, Balance: amount(9_000_000), Spendable: rng.IntN(5) > 0}},
			Bills:    []application.OnboardingBill{}, Living: []application.OnboardingLiving{},
		}
		for i := range rng.IntN(4) {
			first := today.AddDate(0, 0, rng.IntN(100)-60)
			answers.Bills = append(answers.Bills, application.OnboardingBill{Name: "b", Amount: 1 + amount(2_000_000), DueDay: first.Day(), CategoryID: []string{billCat, instalmentCat}[i%2], Account: "a", FirstDueDate: first.Format(time.DateOnly)})
			answers.Living = append(answers.Living, application.OnboardingLiving{Name: "l", CategoryID: []string{foodCat, childCat}[i%2], Amount: amount(1_500_000)})
			answers.LargeCosts = append(answers.LargeCosts, application.OnboardingCost{Name: string(rune('p' + i)), Amount: 1 + amount(5_000_000), Date: today.AddDate(0, 0, rng.IntN(300)).Format(time.DateOnly)})
		}
		preview, err := f.svc.Preview(ctx, "u1", answers)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		charged := map[string]int{}
		var parts []*application.PlanPart
		for _, p := range []*application.PlanPart{preview.First, preview.Full} {
			if p == nil {
				continue
			}
			parts = append(parts, p)
			if in, out := p.Income+p.Shortfall, p.Carried+p.Bills+p.Living+p.Reserve+p.ExistingGoals+p.Dated+p.Savings+p.Unallocated; in != out {
				t.Errorf("seed %d: %d comes in and %d is planned", seed, in, out)
			}
			if min(p.Reserve, p.Dated, p.Savings, p.Unallocated, p.Shortfall, p.Carried) < 0 || (p.Shortfall > 0 && p.Reserve+p.Savings+p.Unallocated+p.ExistingGoals > 0) {
				t.Errorf("seed %d: %+v", seed, p)
			}
			for _, c := range p.Costs {
				charged[c.Name]++
			}
		}
		for _, c := range answers.LargeCosts {
			if charged[c.Name] != 1 {
				t.Errorf("seed %d: cost %s is in %d periods", seed, c.Name, charged[c.Name])
			}
		}
		in := application.ApplyOnboardingInput{Answers: answers, PreviewID: preview.PreviewID, AcknowledgeShortfall: preview.NeedsOK, IdempotencyKey: "first-request"}
		for range 2 {
			if _, err = f.svc.Apply(ctx, "u1", in); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
		}
		if len(f.budgets.ByID) != len(parts) || len(f.accounts.ByID) != 1 || len(f.goals.Items) != len(answers.LargeCosts)+1 || len(f.bills.Items) != len(answers.Bills) {
			t.Fatalf("seed %d: stored %d budgets, %d accounts, %d goals, %d bills", seed, len(f.budgets.ByID), len(f.accounts.ByID), len(f.goals.Items), len(f.bills.Items))
		}
		for _, b := range f.budgets.ByID {
			i := slices.IndexFunc(parts, func(p *application.PlanPart) bool { return p.Start == b.StartDate.Format(time.DateOnly) })
			var living domain.Money
			for _, a := range b.Allocations {
				living += a.Amount
			}
			if p := parts[i]; b.EndDate.Format(time.DateOnly) != p.End || b.ExpectedIncome != p.Income || living != p.Living || b.MinimumBuffer != p.Reserve || b.SavingsCommitment != p.Dated+p.Savings+p.ExistingGoals {
				t.Errorf("seed %d: stored %+v, shown %+v", seed, b, p)
			}
		}
	}
}

func TestOnboardingApplyAsksFirst(t *testing.T) {
	ctx := context.Background()
	poor := family()
	poor.Income, poor.Savings = rp(2_000_000), 0
	apply := func(f *onboardingFixture, answers application.OnboardingAnswers, change func(*application.ApplyOnboardingInput)) error {
		preview, err := f.svc.Preview(ctx, "u1", answers)
		if err != nil {
			t.Fatal(err)
		}
		in := application.ApplyOnboardingInput{Answers: answers, PreviewID: preview.PreviewID, IdempotencyKey: "first-request"}
		change(&in)
		_, err = f.svc.Apply(ctx, "u1", in)
		return err
	}
	nothing := func(*application.ApplyOnboardingInput) {}
	f := newOnboarding(t, "2026-12-24")
	if err := apply(f, poor, nothing); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("a shortfall that nobody confirmed: %v", err)
	}
	if err := apply(f, family(), func(in *application.ApplyOnboardingInput) { in.Answers.Savings++ }); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("other figures than shown: %v", err)
	}
	old := domain.BudgetPeriod{ID: "old", UserID: "u1", StartDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), Status: domain.BudgetActive}
	f.budgets.ByID["old"] = old
	if err := apply(f, family(), nothing); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("a budget in the same days that nobody gave up: %v", err)
	}
	if len(f.accounts.ByID)+len(f.bills.Items)+len(f.goals.Items) != 0 || f.budgets.ByID["old"].Status != domain.BudgetActive {
		t.Error("a refused plan left something behind")
	}
	if err := apply(f, family(), func(in *application.ApplyOnboardingInput) { in.ReplaceBudgets = true }); err != nil || f.budgets.ByID["old"].Status != domain.BudgetClosed {
		t.Errorf("replacing: %v, old budget %s", err, f.budgets.ByID["old"].Status)
	}
	if _, err := f.svc.Preview(ctx, "u1", family()); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("a preview after completing: %v", err)
	}
	if user, err := f.svc.Skip(ctx, "u1"); err != nil || user.Onboarding.Status != domain.OnboardingCompleted {
		t.Errorf("skipping after completing: %s, %v", user.Onboarding.Status, err)
	}
}

// Without the living costs there is nothing to budget, but nothing typed is lost.
func TestOnboardingIncompleteStoresRecordsWithoutABudget(t *testing.T) {
	ctx, f, answers := context.Background(), newOnboarding(t, "2026-12-24"), family()
	answers.Living = nil
	preview, err := f.svc.Preview(ctx, "u1", answers)
	if err != nil {
		t.Fatal(err)
	}
	user, err := f.svc.Apply(ctx, "u1", application.ApplyOnboardingInput{Answers: answers, PreviewID: preview.PreviewID, IdempotencyKey: "first-request"})
	if err != nil || user.Onboarding.Status != domain.OnboardingIncomplete || len(f.budgets.ByID) != 0 || len(f.bills.Items) != 3 || len(f.accounts.ByID) != 1 {
		t.Fatalf("%v, %+v, %d budgets, %d bills", err, user.Onboarding, len(f.budgets.ByID), len(f.bills.Items))
	}
	for _, g := range f.goals.Items {
		if g.MonthlyCommitment != 0 {
			t.Errorf("%s asks for %d without a plan", g.Name, g.MonthlyCommitment)
		}
	}
}

// The part set aside before the payday is held by the first budget, and the goal
// asks for the rest from the payday on.
func TestOnboardingStoresTheLeftover(t *testing.T) {
	ctx, f, answers := context.Background(), newOnboarding(t, "2026-12-26"), family()
	answers.Accounts[0].Balance, answers.Savings, answers.LargeCosts[0].Date, answers.UseLeftover = 8_400_000, 0, "2027-04-01", true
	preview, err := f.svc.Preview(ctx, "u1", answers)
	if err != nil || preview.Leftover != 1_289_677 || preview.NeedsOK {
		t.Fatalf("%+v, %v", preview, err)
	}
	if _, err = f.svc.Apply(ctx, "u1", application.ApplyOnboardingInput{Answers: answers, PreviewID: preview.PreviewID, IdempotencyKey: "onboarding-1"}); err != nil {
		t.Fatal(err)
	}
	for _, g := range f.goals.Items {
		if g.Name == "Sekolah" && (g.TargetAmount != 3_000_000 || g.MonthlyCommitment != 570_108 || g.CommitmentStartsOn.Format(time.DateOnly) != "2027-01-25") {
			t.Errorf("%+v", g)
		}
	}
	for _, b := range f.budgets.ByID {
		held := map[string]domain.Money{"2026-12-26": 1_289_677, "2027-01-25": 570_108}
		if start := b.StartDate.Format(time.DateOnly); b.SavingsCommitment != held[start] {
			t.Errorf("budget from %s holds %d", start, b.SavingsCommitment)
		}
	}
}

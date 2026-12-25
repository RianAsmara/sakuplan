//go:build integration

package integration_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

const (
	randomHistories = 60
	stepsPerHistory = 30
)

// timePasses is a step in which only the clock moves, within one cycle.
const timePasses = "time passing before payday"

// household drives the real services and the model side by side. Zones cover
// both ends of the calendar, a clock change, and one that skips midnight.
type household struct {
	*moneyWorld
	rng   *rand.Rand
	model *moneyModel
	log   []string
}

var householdZones = []string{"Asia/Jakarta", "Asia/Jayapura", "America/New_York", "America/Santiago", "Pacific/Kiritimati", "Pacific/Pago_Pago"}

func newHousehold(t *testing.T, store *postgres.Store, seed uint64) *household {
	t.Helper()
	rng := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec // a fixed seed makes a failure reproducible
	zone, err := time.LoadLocation(householdZones[seed%uint64(len(householdZones))])
	if err != nil {
		t.Fatal(err)
	}
	// Late August, or January before a short February.
	start := []time.Time{time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC), time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)}[seed/uint64(len(householdZones))%2]
	h := &household{rng: rng}
	h.moneyWorld = newMoneyWorld(t, store, start.Add(time.Duration(rng.IntN(14*24*60))*time.Minute))
	h.user.Timezone, h.user.Payday, h.user.MinimumBuffer = zone.String(), 1+rng.IntN(31), domain.Money(rng.IntN(3)*123_457)
	h.user, err = h.users.UpdateProfile(h.ctx, h.user)
	h.must(err)
	h.model = &moneyModel{zone: zone, now: h.now, payday: h.user.Payday, buffer: h.user.MinimumBuffer}
	h.model.accounts = []modelAccount{{id: h.cash.ID, created: h.now, opening: openingBalance, liquid: true}}
	h.addAccount(true)
	h.addAccount(false)
	return h
}

func (h *household) must(err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatalf("%v\n%s", err, h.history())
	}
}

func (h *household) history() string { return strings.Join(h.log, "\n") }

func (h *household) logf(format string, args ...any) {
	h.log = append(h.log, h.now.In(h.model.zone).Format(time.DateTime)+" "+fmt.Sprintf(format, args...))
}

func (h *household) amount() domain.Money { return domain.Money(1 + h.rng.IntN(700_000)) }

// noon stands for a date: local midnight does not exist everywhere every day.
func (h *household) noon(day string) time.Time {
	y, m, d := parseDay(day).Date()
	return time.Date(y, m, d, 12, 0, 0, 0, h.model.zone).UTC()
}

// moment is now or up to 40 days ago, often within a second of local midnight.
func (h *household) moment() time.Time {
	switch h.rng.IntN(4) {
	case 0:
		y, m, d := h.now.In(h.model.zone).Date()
		midnight := time.Date(y, m, d-h.rng.IntN(35), 0, 0, 0, 0, h.model.zone)
		return midnight.Add(time.Duration(h.rng.IntN(2)-1) * time.Second)
	case 1:
		return h.now.Add(-time.Duration(h.rng.IntN(40*24*60)) * time.Minute)
	default:
		return h.now
	}
}

func (h *household) addAccount(liquid bool) {
	h.t.Helper()
	opening := h.amount()
	h.logf("add an account with %d, spendable %t", opening, liquid)
	a, err := h.accounts.Create(h.ctx, domain.FinancialAccount{ID: h.ids.New(), UserID: h.user.ID, Name: h.ids.New(), Type: domain.AccountBank, Currency: "IDR", InitialBalance: opening, Spendable: liquid, CreatedAt: h.now, UpdatedAt: h.now})
	h.must(err)
	h.model.accounts = append(h.model.accounts, modelAccount{id: a.ID, created: h.now, opening: opening, liquid: liquid})
}

func (h *household) account() modelAccount {
	for {
		if a := h.model.accounts[h.rng.IntN(len(h.model.accounts))]; !a.archived {
			return a
		}
	}
}

// moneyRequest is one monetary action. send can be repeated with the same key;
// move is what the model records when it takes effect.
type moneyRequest struct {
	name string
	send func() (transactionID string, err error)
	move modelMove
}

func (h *household) transaction() moneyRequest {
	account, amount, at := h.account(), h.amount(), h.moment()
	in := application.CreateTransactionInput{AccountID: account.id, Amount: amount, OccurredAt: at, IdempotencyKey: h.ids.New()}
	move := modelMove{at: at, change: map[string]domain.Money{account.id: -amount}}
	switch h.rng.IntN(7) {
	case 0, 1:
		in.Type, in.CategoryID = domain.TransactionIncome, salaryCategory
		move.change[account.id], move.income, move.category = amount, amount, salaryCategory
	case 2:
		in.Type, in.Reason = domain.TransactionAdjustment, "selisih kas"
		move.change[account.id] = amount
	case 3, 4:
		to := h.account()
		for to.id == account.id {
			to = h.account()
		}
		in.Type, in.DestinationID = domain.TransactionTransfer, to.id
		move.change[to.id] = amount
	default:
		in.Type, in.CategoryID = domain.TransactionExpense, []string{foodCategory, transportCategory, utilitiesCategory}[h.rng.IntN(3)]
		move.expense, move.category = amount, in.CategoryID
	}
	return moneyRequest{fmt.Sprintf("%s %d at %s", in.Type, amount, at.In(h.model.zone).Format(time.DateTime)), func() (string, error) {
		tx, err := h.txs.Create(h.ctx, h.user.ID, in)
		return tx.ID, err
	}, move}
}

func (h *household) contribution() (moneyRequest, bool) {
	goals := slices.DeleteFunc(slices.Clone(h.model.goals), func(g modelGoal) bool { return g.archived })
	if len(goals) == 0 {
		return moneyRequest{}, false
	}
	goal, account, amount, at := goals[h.rng.IntN(len(goals))], h.account(), h.amount(), h.moment()
	if need := h.model.goalNeeds(goal); need > 0 && h.rng.IntN(2) == 0 {
		at, amount = h.now, min(amount, need)
	}
	for _, a := range h.model.accounts {
		if !a.liquid && !a.archived && h.rng.IntN(3) == 0 {
			account = a
		}
	}
	in := application.ContributeInput{GoalID: goal.id, AccountID: account.id, Amount: amount, OccurredAt: at, IdempotencyKey: h.ids.New()}
	return moneyRequest{fmt.Sprintf("contribute %d at %s", amount, at.In(h.model.zone).Format(time.DateTime)), func() (string, error) {
		c, err := h.saving.Contribute(h.ctx, h.user.ID, in)
		return c.TransactionID, err
	}, modelMove{at: at, change: map[string]domain.Money{account.id: -amount}, goal: goal.id, saved: amount}}, true
}

// payment pays the oldest unpaid due date of a bill, or sometimes a later one.
func (h *household) payment() (moneyRequest, bool) {
	bills := slices.DeleteFunc(slices.Clone(h.model.bills), func(b modelBill) bool { return b.stopped != "" })
	if len(bills) == 0 {
		return moneyRequest{}, false
	}
	bill := bills[h.rng.IntN(len(bills))]
	unpaid := h.model.unpaid(bill, dayAfter(h.model.today(), 70))
	if len(unpaid) == 0 {
		return moneyRequest{}, false
	}
	due := unpaid[0]
	if h.rng.IntN(3) == 0 {
		due = unpaid[h.rng.IntN(len(unpaid))]
	}
	in := application.MarkBillPaidInput{BillID: bill.id, DueDate: h.noon(due), IdempotencyKey: h.ids.New(), Timezone: h.user.Timezone}
	return moneyRequest{fmt.Sprintf("pay %d due %s", bill.amount, due), func() (string, error) {
		o, err := h.paying.MarkPaid(h.ctx, h.user.ID, in)
		return o.TransactionID, err
	}, modelMove{at: h.now, change: map[string]domain.Money{h.cash.ID: -bill.amount}, expense: bill.amount, category: utilitiesCategory, bill: bill.id, due: due}}, true
}

func (h *household) anyRequest() moneyRequest {
	switch h.rng.IntN(3) {
	case 0:
		if r, ok := h.payment(); ok {
			return r
		}
	case 1:
		if r, ok := h.contribution(); ok {
			return r
		}
	}
	return h.transaction()
}

// do sends a request and records it in the model.
func (h *household) do(r moneyRequest) *modelMove {
	h.t.Helper()
	h.logf("%s", r.name)
	id, err := r.send()
	h.must(err)
	r.move.id = id
	h.model.moves = append(h.model.moves, r.move)
	return &h.model.moves[len(h.model.moves)-1]
}

func (h *household) undo(move *modelMove) {
	h.t.Helper()
	h.logf("reverse the transaction of %s", h.model.day(move.at))
	h.reverse(move.id)
	move.reversed = true
}

func (h *household) allLiquid(move modelMove) bool {
	for _, a := range h.model.accounts {
		if _, touched := move.change[a.id]; touched && !a.liquid {
			return false
		}
	}
	return true
}

// step does one random thing. It names what it did when until_payday has to stay
// as it was.
func (h *household) step() (untilPaydayUnchangedBy string) {
	h.t.Helper()
	switch h.rng.IntN(17) {
	case 0, 1:
		payday := h.model.lastPayday()
		h.now = h.now.Add(time.Duration(1+h.rng.IntN(4*24*60)) * time.Minute)
		h.clock.now, h.model.now = h.now, h.now
		h.logf("time passes")
		if h.model.lastPayday() == payday {
			return timePasses
		}
	case 2:
		bill := domain.RecurringBill{Name: "Tagihan", Amount: h.amount(), DueDay: 1 + h.rng.IntN(31), Frequency: domain.BillMonthly, CategoryID: utilitiesCategory, AccountID: h.cash.ID}
		first := h.model.today()
		if h.rng.IntN(2) == 0 {
			first = dayAfter(first, h.rng.IntN(100)-60)
			for !isDueDay(first, bill.DueDay) {
				first = dayAfter(first, 1)
			}
			bill.FirstDueDate = parseDay(first)
		}
		h.logf("add a bill of %d due on the %d, first %s", bill.Amount, bill.DueDay, first)
		created, err := h.paying.Create(h.ctx, h.user, bill)
		h.must(err)
		h.model.bills = append(h.model.bills, modelBill{id: created.ID, amount: bill.Amount, dueDay: bill.DueDay, first: first})
	case 3:
		goal := domain.SavingGoal{Name: h.ids.New(), MonthlyCommitment: h.amount(), TargetAmount: h.amount() * domain.Money(1+h.rng.IntN(4))}
		starts := h.model.today()
		if h.rng.IntN(3) == 0 {
			starts = dayAfter(starts, h.rng.IntN(20))
			goal.CommitmentStartsOn = parseDay(starts)
		}
		h.logf("add a goal of %d, %d a cycle from %s", goal.TargetAmount, goal.MonthlyCommitment, starts)
		created, err := h.saving.Create(h.ctx, h.user, goal)
		h.must(err)
		h.model.goals = append(h.model.goals, modelGoal{id: created.ID, monthly: goal.MonthlyCommitment, target: goal.TargetAmount, starts: starts})
	case 4:
		h.newBudget()
	case 5:
		if len(h.model.moves) > 0 {
			if move := &h.model.moves[h.rng.IntN(len(h.model.moves))]; !move.reversed {
				h.undo(move)
			}
		}
	case 6:
		open := 0
		for _, a := range h.model.accounts {
			if !a.archived {
				open++
			}
		}
		// The first account pays the bills, and a transfer needs a second one.
		if i := 1 + h.rng.IntN(len(h.model.accounts)-1); open > 3 && !h.model.accounts[i].archived {
			h.logf("archive an account")
			h.must(h.accounts.Archive(h.ctx, h.user.ID, h.model.accounts[i].id, h.now))
			h.model.accounts[i].archived = true
		} else {
			h.addAccount(h.rng.IntN(3) > 0)
		}
	case 7, 8:
		if r, ok := h.payment(); ok {
			reserved := r.move.due <= h.model.nextPayday()
			h.do(r)
			if reserved {
				return "paying a reserved bill"
			}
		}
	case 9, 10:
		if r, ok := h.contribution(); ok {
			liquid := h.allLiquid(r.move)
			missing := domain.Money(0)
			for _, g := range h.model.goals {
				if g.id == r.move.goal {
					missing = g.target - h.model.saved(g.id, anyDay) - r.move.saved
				}
			}
			outsideTarget := missing >= h.model.goalCommitment(r.move.goal)
			committed := liquid && r.move.at.Equal(h.now) && slices.ContainsFunc(h.model.goals, func(g modelGoal) bool {
				return g.id == r.move.goal && r.move.saved <= h.model.goalNeeds(g)
			})
			h.do(r)
			if committed {
				return "contributing within the commitment"
			}
			if !liquid && outsideTarget {
				return "contributing from savings, far from the target"
			}
		}
	case 11, 12:
		if len(h.model.bills) > 0 {
			h.stopOrStart(&h.model.bills[h.rng.IntN(len(h.model.bills))])
		}
	case 13:
		if len(h.model.goals) > 0 {
			goal := &h.model.goals[h.rng.IntN(len(h.model.goals))]
			goal.archived = !goal.archived
			h.logf("goal archived: %t", goal.archived)
			status := domain.GoalActive
			if goal.archived {
				status = domain.GoalArchived
			}
			_, err := h.saving.SetStatus(h.ctx, h.user.ID, goal.id, status)
			h.must(err)
		}
	case 14:
		released := h.rng.IntN(3) > 0
		h.logf("buffer released: %t", released)
		user, err := h.releasing.SetReleased(h.ctx, h.user.ID, released)
		h.must(err)
		h.user = user
		if !released {
			h.model.released = ""
		} else if h.model.released == "" || !h.model.thisCycle(h.model.released) {
			h.model.released = h.model.today()
		}
	default:
		r := h.transaction()
		h.do(r)
		if len(r.move.change) == 2 && h.allLiquid(r.move) {
			return "a transfer between liquid accounts"
		}
	}
	return ""
}

func (h *household) stopOrStart(bill *modelBill) {
	h.t.Helper()
	start := bill.stopped != ""
	h.logf("bill of %d due on the %d active: %t", bill.amount, bill.dueDay, start)
	_, err := h.paying.SetActive(h.ctx, h.user, bill.id, start)
	h.must(err)
	if start {
		bill.pauses = append(bill.pauses, [2]string{bill.stopped, h.model.today()})
		bill.stopped = ""
	} else {
		bill.stopped = h.model.today()
	}
}

// newBudget adds a budget from today and checks the shortfall it reports.
func (h *household) newBudget() {
	h.t.Helper()
	start := h.model.today()
	end := dayAfter(start, h.rng.IntN(45))
	overlaps := h.model.activeBudget() != nil
	b := modelBudget{start: start, end: end, savings: h.amount(), buffer: h.amount() / 4, allocations: map[string]domain.Money{foodCategory: h.amount(), utilitiesCategory: h.amount()}}
	income := h.amount() * 4
	h.logf("budget until %s with income %d", end, income)
	draft, err := h.budgeting.CreateDraft(h.ctx, h.user.ID, application.CreateBudgetInput{StartDate: h.noon(start), EndDate: h.noon(end), ExpectedIncome: income, SavingsCommitment: b.savings, MinimumBuffer: b.buffer, Allocations: b.allocations, Timezone: h.user.Timezone})
	h.must(err)

	want := h.model.billsDue(start, end) + b.savings + b.buffer + b.allocations[foodCategory] + b.allocations[utilitiesCategory] - income
	_, err = h.budgeting.Activate(h.ctx, h.user, draft.ID, false)
	var shortfall domain.BudgetShortfallError
	if warned := errors.As(err, &shortfall); warned != (want > 0) || (warned && shortfall.Shortfall != want) {
		h.t.Fatalf("shortfall: got %+v, want %d (%v)\n%s", shortfall, want, err, h.history())
	} else if warned {
		_, err = h.budgeting.Activate(h.ctx, h.user, draft.ID, true)
	}
	if overlaps {
		if !errors.Is(err, domain.ErrConflict) {
			h.t.Fatalf("overlapping budget: got %v, want a conflict\n%s", err, h.history())
		}
		return
	}
	h.must(err)
	h.model.budgets = append(h.model.budgets, b)
}

// shown collects the figures the API serves.
func (h *household) shown(rangeStart, rangeEnd string) moneyFigures {
	h.t.Helper()
	out := moneyFigures{NextDue: map[string]string{}, Saved: map[string]domain.Money{}, Balances: map[string]domain.Money{}}
	safe, err := h.planning.SafeToSpend(h.ctx, h.user, h.now)
	h.must(err)
	dashboard, err := h.reporting.Dashboard(h.ctx, h.user, h.now)
	h.must(err)
	if dashboard.LiquidBalance != safe.LiquidBalance || dashboard.SafeToSpendToday != safe.Daily || dashboard.SafeToSpendUntilPayday != safe.UntilPayday || dashboard.AwaitingIncome != safe.AwaitingIncome || dashboard.BudgetRemaining != dashboard.BudgetTotal-dashboard.BudgetUsed {
		h.t.Fatalf("dashboard %+v disagrees with safe-to-spend %+v\n%s", dashboard, safe, h.history())
	}
	out.Safe, out.DaysUntilPayday, out.BudgetTotal, out.BudgetUsed = safe, dashboard.DaysUntilPayday, dashboard.BudgetTotal, dashboard.BudgetUsed
	if dashboard.UpcomingBill != nil {
		out.NextBillDue = h.model.day(dashboard.UpcomingBill.DueDate)
	}
	for _, g := range dashboard.Goals {
		out.Saved[g.GoalID] = g.Contributed
	}
	bills, err := h.bills.List(h.ctx, h.user.ID, true)
	h.must(err)
	for _, b := range bills {
		out.NextDue[b.ID] = b.NextUnpaidOccurrence(h.model.zone).Format(time.DateOnly)
	}
	for _, a := range h.model.accounts {
		out.Balances[a.id], err = h.accounts.Balance(h.ctx, h.user.ID, a.id)
		h.must(err)
	}
	out.Month = h.cashFlow(application.CashFlowInput{})
	out.Range = h.cashFlow(application.CashFlowInput{Start: parseDay(rangeStart), End: parseDay(rangeEnd)})
	return out
}

// cashFlow reads one report in all three groupings. The totals, the categories
// and every grouping of the trend must add up to the same money.
func (h *household) cashFlow(in application.CashFlowInput) cashFigures {
	h.t.Helper()
	var out cashFigures
	for _, groupBy := range []string{"month", "week", "day"} {
		in.GroupBy = groupBy
		report, err := h.reporting.CashFlow(h.ctx, h.user, in)
		h.must(err)
		out = cashFigures{Income: report.Income, Expenses: report.Expenses, ByCategory: map[string]domain.Money{}, ByDay: map[string][2]domain.Money{}}
		var income, expenses, byCategory domain.Money
		for _, p := range report.Trend {
			income += p.Income
			expenses += p.Expenses
			if p.Income+p.Expenses > 0 {
				out.ByDay[h.model.day(p.BucketStart)] = [2]domain.Money{p.Income, p.Expenses}
			}
		}
		for _, c := range report.CategoryBreakdown {
			byCategory += c.Amount
			out.ByCategory[c.CategoryID] = c.Amount
		}
		if income != report.Income || expenses != report.Expenses || byCategory != report.Expenses || report.NetCashFlow != report.Income-report.Expenses {
			h.t.Fatalf("report by %s does not add up: %+v\n%s", groupBy, report, h.history())
		}
	}
	return out // by day
}

func (h *household) want(what string, got, want moneyFigures) {
	h.t.Helper()
	if !reflect.DeepEqual(got, want) {
		h.t.Fatalf("%s\n got %+v\nwant %+v\n%s", what, got, want, h.history())
	}
}

func TestPostgresMoneyFiguresMatchAnIndependentCalculation(t *testing.T) {
	store, cleanup := startPostgres(t)
	defer cleanup()
	const differ = "figures differ from the independent calculation"
	var mu sync.Mutex
	invariants := map[string]int{}
	// The outer Run waits for the parallel histories, each of its own user.
	t.Run("histories", func(t *testing.T) {
		for seed := range uint64(randomHistories) {
			t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
				t.Parallel()
				h := newHousehold(t, store, seed)
				for range stepsPerHistory {
					before := h.model.figures("", "").Safe.UntilPayday
					unchangedBy := h.step()
					start := dayAfter(h.model.today(), -h.rng.IntN(60))
					end := dayAfter(start, h.rng.IntN(60))
					figures := h.shown(start, end)
					h.want(differ, figures, h.model.figures(start, end))

					if unchangedBy != "" {
						mu.Lock()
						invariants[unchangedBy]++
						mu.Unlock()
						// A budget or a goal that begins may reserve more, never less.
						if after := figures.Safe.UntilPayday; after > before || after != before && unchangedBy != timePasses {
							t.Fatalf("%s changed until_payday from %d to %d\n%s", unchangedBy, before, figures.Safe.UntilPayday, h.history())
						}
					}
					if s := figures.Safe; s.UntilPayday >= 0 && s.Daily*domain.Money(s.DaysRemaining) > s.UntilPayday {
						t.Fatalf("the daily amount overspends: %+v\n%s", s, h.history())
					}

					// Sending a request again changes nothing, and reversing it
					// brings back every figure.
					r := h.anyRequest()
					move := h.do(r)
					once := h.shown(start, end)
					h.want(differ, once, h.model.figures(start, end))
					if id, err := r.send(); err != nil || id != move.id {
						t.Fatalf("retry returned %s, %v, want %s\n%s", id, err, move.id, h.history())
					}
					h.want("a retry changed a figure", h.shown(start, end), once)
					h.undo(move)
					h.want("reversing did not bring back every figure", h.shown(start, end), figures)
					if id, err := r.send(); err != nil || id != move.id {
						t.Fatalf("retry after the reversal returned %s, %v, want %s\n%s", id, err, move.id, h.history())
					}
					h.want("a retry after the reversal changed a figure", h.shown(start, end), figures)
				}
			})
		}
	})
	// A rule that never came up was not tested.
	t.Logf("until_payday stayed the same: %v", invariants)
	for _, name := range []string{"paying a reserved bill", "contributing within the commitment", "contributing from savings, far from the target", "a transfer between liquid accounts", timePasses} {
		if invariants[name] < 10 {
			t.Errorf("%s came up only %d times", name, invariants[name])
		}
	}
}

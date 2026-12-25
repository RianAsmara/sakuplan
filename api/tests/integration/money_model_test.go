//go:build integration

package integration_test

import (
	"slices"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

// moneyModel recalculates docs/FINANCIAL_RULES.md the slow, obvious way: it
// keeps what happened as plain records and walks the calendar one day at a time,
// comparing dates as "2006-01-02" text. It shares no code with the services.
type moneyModel struct {
	zone     *time.Location
	now      time.Time
	payday   int
	buffer   domain.Money
	released string // the day the buffer was released, "" when it is not
	accounts []modelAccount
	moves    []modelMove
	bills    []modelBill
	goals    []modelGoal
	budgets  []modelBudget
}

type modelAccount struct {
	id       string
	created  time.Time
	opening  domain.Money
	liquid   bool
	archived bool
}

// modelMove is one transaction. A reversed one is treated as if it never was.
type modelMove struct {
	id       string
	at       time.Time
	change   map[string]domain.Money // per account
	income   domain.Money
	expense  domain.Money
	category string
	bill     string // with due, set for a bill payment
	due      string
	goal     string // with saved, set for a contribution
	saved    domain.Money
	reversed bool
}

type modelBill struct {
	id      string
	amount  domain.Money
	dueDay  int
	first   string      // nothing is owed for a date before this one
	stopped string      // the day it was stopped, "" while active
	pauses  [][2]string // stopped and started again
}

type modelGoal struct {
	id              string
	monthly, target domain.Money
	starts          string // the first day it asks for its commitment
	archived        bool
}

type modelBudget struct {
	start, end      string
	savings, buffer domain.Money
	allocations     map[string]domain.Money
}

// moneyFigures is everything the app shows that this test compares.
type moneyFigures struct {
	Safe            domain.SafeToSpend
	DaysUntilPayday int
	BudgetTotal     domain.Money
	BudgetUsed      domain.Money
	NextBillDue     string
	NextDue         map[string]string // per bill
	Saved           map[string]domain.Money
	Balances        map[string]domain.Money
	Month           cashFigures
	Range           cashFigures
}

type cashFigures struct {
	Income, Expenses domain.Money
	ByCategory       map[string]domain.Money
	ByDay            map[string][2]domain.Money // income and expenses; quiet days left out
}

func parseDay(day string) time.Time {
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		panic(err)
	}
	return d
}

func dayAfter(day string, n int) string {
	return parseDay(day).AddDate(0, 0, n).Format(time.DateOnly)
}

// isDueDay tells whether a day-of-month rule (a due day or a payday) hits day.
func isDueDay(day string, dueDay int) bool {
	d := parseDay(day)
	lastOfMonth := d.AddDate(0, 0, 1).Day() == 1
	return d.Day() == dueDay || (lastOfMonth && dueDay > d.Day())
}

func (m *moneyModel) day(at time.Time) string { return at.In(m.zone).Format(time.DateOnly) }
func (m *moneyModel) today() string           { return m.day(m.now) }

func (m *moneyModel) paydayAfter(day string) string {
	for day = dayAfter(day, 1); !isDueDay(day, m.payday); day = dayAfter(day, 1) {
	}
	return day
}

// salaryDay is when the salary of a payday came in: up to seven days before it,
// or else on it. Salary earlier in that cycle, except in its first week, belongs
// to someone who is paid more often, and then nothing came early.
func (m *moneyModel) salaryDay(payday string) string {
	came := payday
	for i := 1; ; i++ {
		day := dayAfter(payday, -i)
		if isDueDay(dayAfter(day, -7), m.payday) || dayAfter(payday, -35) > day {
			break
		}
		if day > m.today() || !slices.ContainsFunc(m.moves, func(v modelMove) bool {
			return !v.reversed && v.category == salaryCategory && m.day(v.at) == day
		}) {
			continue
		}
		if i > 7 {
			came = payday
			break
		}
		came = day
	}
	if came != payday {
		return came
	}
	// A budget from such a day through the whole cycle says the same.
	for _, b := range m.budgets {
		if b.start <= m.today() && b.start < payday && b.start >= dayAfter(payday, -7) && dayAfter(b.end, 1) == m.paydayAfter(payday) {
			return b.start
		}
	}
	return payday
}

// cyclePayday is the payday whose salary the user lives on.
func (m *moneyModel) cyclePayday() string {
	if next := m.paydayAfter(m.today()); m.salaryDay(next) < next {
		return next
	}
	day := m.today()
	for !isDueDay(day, m.payday) {
		day = dayAfter(day, -1)
	}
	return day
}

func (m *moneyModel) nextPayday() string { return m.paydayAfter(m.cyclePayday()) }

// counted is the last day whose goals and budgets ask for money by now.
func (m *moneyModel) counted() string { return max(m.today(), m.cyclePayday()) }

func (m *moneyModel) isPaid(billID, due string) bool {
	return slices.ContainsFunc(m.moves, func(v modelMove) bool { return !v.reversed && v.bill == billID && v.due == due })
}

// owed tells whether an unpaid bill is to be paid on day: it is due then, and
// the bill was not stopped before and started again after.
func (m *moneyModel) owed(b modelBill, day string) bool {
	for _, p := range b.pauses {
		if p[0] < day && day < p[1] {
			return false
		}
	}
	return isDueDay(day, b.dueDay) && !m.isPaid(b.id, day)
}

func (m *moneyModel) unpaid(b modelBill, through string) []string {
	var out []string
	for day := b.first; day <= through; day = dayAfter(day, 1) {
		if m.owed(b, day) {
			out = append(out, day)
		}
	}
	return out
}

func (m *moneyModel) nextUnpaid(b modelBill) string {
	for day := b.first; ; day = dayAfter(day, 1) {
		if m.owed(b, day) {
			return day
		}
	}
}

func (m *moneyModel) billsDue(first, last string) domain.Money {
	var total domain.Money
	for _, b := range m.bills {
		for day := first; day <= last; day = dayAfter(day, 1) {
			if day >= b.first && (m.isPaid(b.id, day) || b.stopped == "" && m.owed(b, day)) {
				total += b.amount
			}
		}
	}
	return total
}

func (m *moneyModel) balance(accountID string) domain.Money {
	var total domain.Money
	for _, a := range m.accounts {
		if a.id == accountID {
			total = a.opening
		}
	}
	for _, v := range m.moves {
		if !v.reversed {
			total += v.change[accountID]
		}
	}
	return total
}

// saved totals contributions to a goal, or to all goals for "", over the days
// that match.
func (m *moneyModel) saved(goalID string, match func(day string) bool) domain.Money {
	var total domain.Money
	for _, v := range m.moves {
		if !v.reversed && v.goal != "" && (goalID == "" || v.goal == goalID) && match(m.day(v.at)) {
			total += v.saved
		}
	}
	return total
}

// savedSpendable is saved, leaving out accounts that are not spendable.
func (m *moneyModel) savedSpendable(goalID string, match func(day string) bool) domain.Money {
	total := m.saved(goalID, match)
	for _, a := range m.accounts {
		for _, v := range m.moves {
			if _, from := v.change[a.id]; from && !a.liquid && !v.reversed && v.goal != "" && (goalID == "" || v.goal == goalID) && match(m.day(v.at)) {
				total -= v.saved
			}
		}
	}
	return total
}

// cycleStart is the first day of the cycle, which may be today.
func (m *moneyModel) cycleStart() string { return m.salaryDay(m.cyclePayday()) }

func (m *moneyModel) thisCycle(day string) bool { return day >= m.cycleStart() }

// awaitingIncome looks for income from three days before the last payday on. A
// user who opened the first account on that payday or later is not asked.
func (m *moneyModel) awaitingIncome() bool {
	payday := m.cyclePayday()
	if m.cycleStart() < payday {
		return false
	}
	opened := m.today()
	for _, a := range m.accounts {
		opened = min(opened, m.day(a.created))
	}
	for _, v := range m.moves {
		if !v.reversed && v.income > 0 && m.day(v.at) >= dayAfter(payday, -3) {
			return false
		}
	}
	return opened < payday
}

func anyDay(string) bool { return true }

func (m *moneyModel) thisMonth(day string) bool { return day[:7] == m.today()[:7] }

func (m *moneyModel) goalCommitment(goalID string) domain.Money {
	for _, g := range m.goals {
		if g.id == goalID {
			return g.monthly
		}
	}
	return 0
}

// goalNeeds is what a goal still reserves in this cycle.
func (m *moneyModel) goalNeeds(g modelGoal) domain.Money {
	if m.counted() < g.starts {
		return 0
	}
	need := g.monthly - m.savedSpendable(g.id, m.thisCycle)
	if missing := g.target - m.saved(g.id, anyDay); missing < need {
		need = missing
	}
	if need < 0 {
		return 0
	}
	return need
}

func (m *moneyModel) activeBudget() *modelBudget {
	for i, b := range m.budgets {
		if b.start <= m.today() && m.today() <= b.end {
			return &m.budgets[i]
		}
	}
	return nil
}

func (m *moneyModel) cash(match func(day string) bool) cashFigures {
	out := cashFigures{ByCategory: map[string]domain.Money{}, ByDay: map[string][2]domain.Money{}}
	for _, v := range m.moves {
		day := m.day(v.at)
		if v.reversed || v.income+v.expense == 0 || !match(day) {
			continue
		}
		out.Income += v.income
		out.Expenses += v.expense
		if v.expense > 0 {
			out.ByCategory[v.category] += v.expense
		}
		sums := out.ByDay[day]
		out.ByDay[day] = [2]domain.Money{sums[0] + v.income, sums[1] + v.expense}
	}
	return out
}

func (m *moneyModel) figures(rangeStart, rangeEnd string) moneyFigures {
	out := moneyFigures{NextDue: map[string]string{}, Saved: map[string]domain.Money{}, Balances: map[string]domain.Money{}}
	safe := &out.Safe
	for _, a := range m.accounts {
		out.Balances[a.id] = m.balance(a.id)
		if a.liquid && !a.archived {
			safe.LiquidBalance += out.Balances[a.id]
		}
	}
	payday := m.nextPayday()
	for _, b := range m.bills {
		if b.stopped != "" {
			continue
		}
		safe.UpcomingBills += b.amount * domain.Money(len(m.unpaid(b, payday)))
		next := m.nextUnpaid(b)
		out.NextDue[b.id] = next
		if out.NextBillDue == "" || next < out.NextBillDue {
			out.NextBillDue = next
		}
	}
	for _, g := range m.goals {
		if g.archived {
			continue
		}
		out.Saved[g.id] = m.saved(g.id, anyDay)
		safe.RemainingSavingsCommitment += m.goalNeeds(g)
	}
	safe.MinimumBuffer = m.buffer
	for _, b := range m.budgets {
		if b.start > m.counted() || b.end < m.cycleStart() {
			continue
		}
		from := b.start
		if from == m.cyclePayday() {
			from = m.cycleStart()
		}
		sinceStart := func(day string) bool { return day >= from }
		if left := b.savings - m.savedSpendable("", sinceStart); left > safe.RemainingSavingsCommitment {
			safe.RemainingSavingsCommitment = left
		}
		if b.buffer > safe.MinimumBuffer {
			safe.MinimumBuffer = b.buffer
		}
	}
	if m.released != "" && m.thisCycle(m.released) {
		safe.MinimumBuffer, safe.BufferReleased = 0, true
	}
	if b := m.activeBudget(); b != nil {
		inPeriod := func(day string) bool { return b.start <= day && day <= b.end }
		for _, amount := range b.allocations {
			out.BudgetTotal += amount
		}
		for _, v := range m.moves {
			if _, allocated := b.allocations[v.category]; allocated && !v.reversed && v.bill == "" && inPeriod(m.day(v.at)) {
				out.BudgetUsed += v.expense
			}
		}
	}
	safe.UntilPayday = safe.LiquidBalance - safe.UpcomingBills - safe.RemainingSavingsCommitment - safe.MinimumBuffer
	for day := m.today(); day <= payday; day = dayAfter(day, 1) {
		safe.DaysRemaining++
	}
	out.DaysUntilPayday = safe.DaysRemaining - 1
	safe.AwaitingIncome = m.awaitingIncome()
	safe.Daily = safe.UntilPayday / domain.Money(safe.DaysRemaining)
	switch {
	case safe.UntilPayday < 0:
		safe.RiskLevel = "high"
	case safe.Daily == 0:
		safe.RiskLevel = "attention"
	default:
		safe.RiskLevel = "healthy"
	}
	out.Month = m.cash(m.thisMonth)
	out.Range = m.cash(func(day string) bool { return rangeStart <= day && day <= rangeEnd })
	return out
}

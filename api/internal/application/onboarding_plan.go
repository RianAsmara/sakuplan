package application

import (
	"slices"
	"strings"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

// The first plan of a new user (ONB-003). The rules and a worked example are in
// docs/superpowers/specs/2026-12-24-onboarding-plan-design.md. This file only
// calculates; onboarding.go reads and stores.

const (
	instalmentCategory = "00000000-0000-4000-8000-000000000110"

	reservePercent = 5
	// Limits for lenders, used to warn: above the first, from the second on.
	instalmentsHigh     = 30
	instalmentsVeryHigh = 40
)

const (
	WarnShortfallFirst   = "SHORTFALL_BEFORE_PAYDAY"
	WarnShortfall        = "SHORTFALL"
	WarnCostsPostponed   = "LARGE_COSTS_POSTPONED"
	WarnGoalsDoNotFit    = "EXISTING_GOALS_DO_NOT_FIT"
	WarnInstalments      = "INSTALMENTS_HIGH"
	WarnInstalmentsHeavy = "INSTALMENTS_VERY_HIGH"
	WarnIncomeNotCounted = "FUTURE_INCOME_NOT_COUNTED"
	WarnSavingsLowered   = "SAVINGS_LOWERED"
	// WarnSalaryEarly tells that the money has to last until the payday after
	// the coming one.
	WarnSalaryEarly = "SALARY_ALREADY_IN"
)

const (
	sourceAnswer   = "answer"
	sourceEstimate = "estimate"
)

type planLiving struct {
	name, category string
	amount         domain.Money
}

type planCost struct {
	name   string
	amount domain.Money
	due    time.Time
}

// planFacts is everything the calculation uses. Nil bills or living and a nil
// income mean that the question was not answered.
type planFacts struct {
	today          time.Time // calendar date
	location       *time.Location
	payday         int
	nextIncome     time.Time // zero: on the payday
	incomeReceived bool
	incomeVaries   bool
	income         *domain.Money
	liquid         domain.Money
	hasAccount     bool
	bills          []domain.RecurringBill
	billsUnsure    bool
	living         []planLiving
	costs          []planCost
	existingGoals  domain.Money // what active goals ask for in the full cycle
	goalsBefore    domain.Money // and what they still ask for in the present one
	profileBuffer  domain.Money
	savings        domain.Money
	reserve        *domain.Money
	useLeftover    bool
}

type PlanLine struct {
	Name       string       `json:"name"`
	CategoryID string       `json:"category_id,omitempty"`
	Amount     domain.Money `json:"amount"`
	Source     string       `json:"source"`
}

// PlanCost is a large cost to come. Amount is what the period sets aside.
type PlanCost struct {
	Name      string       `json:"name"`
	Amount    domain.Money `json:"amount"`
	Needed    domain.Money `json:"needed"`
	Due       string       `json:"due"`
	Postponed bool         `json:"postponed"`
}

// PlanPart is one period. Always:
//
//	income + shortfall = carried + bills + living + reserve + existing goals + dated + savings + unallocated
type PlanPart struct {
	Start         string       `json:"start"`
	End           string       `json:"end"`
	Income        domain.Money `json:"income"`
	Carried       domain.Money `json:"carried_shortfall"`
	Bills         domain.Money `json:"bills"`
	Living        domain.Money `json:"living"`
	Reserve       domain.Money `json:"reserve"`
	ExistingGoals domain.Money `json:"existing_goals"`
	Dated         domain.Money `json:"dated"`
	Savings       domain.Money `json:"savings"`
	Unallocated   domain.Money `json:"unallocated"`
	Shortfall     domain.Money `json:"shortfall"`
	BillLines     []PlanLine   `json:"bill_lines"`
	LivingLines   []PlanLine   `json:"living_lines"`
	Costs         []PlanCost   `json:"costs"`

	start, end time.Time
}

type OnboardingPlan struct {
	Date string `json:"date"`
	// Missing lists the unanswered questions the plan cannot do without. There
	// are no periods then.
	Missing []string  `json:"missing"`
	First   *PlanPart `json:"first"`
	Full    *PlanPart `json:"full"`
	// MostSavings is what can be saved per cycle at most.
	MostSavings domain.Money `json:"most_savings"`
	// MostReserve is the largest reserve the user can choose.
	MostReserve domain.Money `json:"most_reserve"`
	// ExtraMoney is money in hand on payday beyond the salary.
	ExtraMoney domain.Money `json:"extra_money"`
	// MostReserve and the profile's buffer limit what the user can choose.
	LeastReserve domain.Money `json:"least_reserve"`
	// OneMonth is every bill once and a month of living costs.
	OneMonth domain.Money `json:"one_month"`
	// BillsOnPayday are due on the next payday itself. Safe-to-spend holds them.
	BillsOnPayday domain.Money `json:"bills_on_payday"`
	Instalments   domain.Money `json:"instalments"`
	// Leftover is what the first part can give to large costs that are not
	// covered. It is used only when the user says so.
	Leftover domain.Money `json:"leftover"`
	Warnings []string     `json:"warnings"`

	goalsStart time.Time
}

// Deficit tells whether the user has to confirm that the money is not enough.
func (p OnboardingPlan) Deficit() bool {
	return slices.ContainsFunc(p.Warnings, func(w string) bool {
		return w == WarnShortfallFirst || w == WarnShortfall || w == WarnGoalsDoNotFit
	})
}

// onboardingCycle gives the first day of the full cycle, the payday it belongs
// to and its last day.
//
// Money that is still to come up to a week late moves the start. Money that comes
// early does not: the plan then asks a little too much of the money in hand.
// When the early money is
// already in, the cycle starts today, or it would be counted once more.
func onboardingCycle(today, nextIncome time.Time, received bool, day int) (start, payday, end time.Time, err error) {
	last, next := lastPayday(today, day), nextPayday(today, day)
	switch {
	case last.Equal(today) && (received || nextIncome.IsZero()):
		start, payday = today, today
	case received && daysBetween(today, next) <= maxDaysOffPayday:
		start, payday = today, next
	case nextIncome.IsZero():
		start, payday = next, next
	case nextIncome.Before(today):
		return start, payday, end, domain.ErrInvalidInput
	default:
		for _, candidate := range []time.Time{last, next} {
			if away := daysBetween(candidate, nextIncome); away >= -maxDaysOffPayday && away <= maxDaysOffPayday {
				payday = candidate
			}
		}
		if payday.IsZero() {
			return start, payday, end, domain.ErrInvalidInput
		}
		start = laterOf(nextIncome, payday)
	}
	return start, payday, nextPayday(payday, day).AddDate(0, 0, -1), nil
}

// planOnboarding expects amounts from checkedFacts: none negative except
// liquid, and small enough that no sum here can overflow.
func planOnboarding(f planFacts) (OnboardingPlan, error) {
	start, payday, end, err := onboardingCycle(f.today, f.nextIncome, f.incomeReceived, f.payday)
	if err != nil {
		return OnboardingPlan{}, err
	}
	plan := OnboardingPlan{Date: f.today.Format(time.DateOnly), Missing: []string{}, Warnings: []string{}, goalsStart: laterOf(start, payday)}
	if f.income == nil {
		plan.Missing = append(plan.Missing, "income")
	}
	if !f.hasAccount {
		plan.Missing = append(plan.Missing, "accounts")
	}
	if f.bills == nil || f.billsUnsure {
		plan.Missing = append(plan.Missing, "bills")
	}
	if f.living == nil {
		plan.Missing = append(plan.Missing, "living")
	}
	if len(plan.Missing) > 0 {
		return plan, nil
	}
	upcoming := nextPayday(f.today, f.payday)
	if start.Before(payday) {
		upcoming = nextPayday(payday, f.payday)
	}
	for _, b := range f.bills {
		plan.BillsOnPayday += b.Amount * domain.Money(len(unpaidWithin(b, upcoming, upcoming, f.location)))
		if b.FirstOccurrence(f.location).After(end) {
			continue
		}
		plan.OneMonth += b.Amount
		if b.CategoryID == instalmentCategory {
			plan.Instalments += b.Amount
		}
	}
	for _, l := range f.living {
		plan.OneMonth += l.amount
	}
	if start.After(f.today) {
		first := f.firstPart(start.AddDate(0, 0, -1))
		plan.First = &first
		// Whoever earns along the way can still make up for it.
		if first.Shortfall > 0 && !f.incomeVaries {
			plan.Warnings = append(plan.Warnings, WarnShortfallFirst)
		}
		if f.incomeVaries {
			plan.Warnings = append(plan.Warnings, WarnIncomeNotCounted)
		}
		if first.ExistingGoals < f.goalsBefore {
			plan.Warnings = append(plan.Warnings, WarnGoalsDoNotFit)
		}
	} else if payday.After(start) {
		plan.Warnings = append(plan.Warnings, WarnSalaryEarly)
	}
	warnings := slices.Clone(plan.Warnings)
	f.fullCycle(&plan, start, end, payday)
	if plan.Leftover = f.leftover(plan); plan.Leftover > 0 && f.useLeftover {
		plan.Warnings = warnings
		f.costs = plan.First.setAside(f.costs, plan.Leftover, start)
		f.fullCycle(&plan, start, end, payday)
	}
	if income := *f.income; income > 0 && plan.Instalments > 0 {
		switch {
		case plan.Instalments*100 >= income*instalmentsVeryHigh:
			plan.Warnings = append(plan.Warnings, WarnInstalmentsHeavy)
		case plan.Instalments*100 > income*instalmentsHigh:
			plan.Warnings = append(plan.Warnings, WarnInstalments)
		}
	}
	return plan, nil
}

// firstPart runs from today to end and is paid from money in hand alone.
func (f planFacts) firstPart(end time.Time) PlanPart {
	part := newPlanPart(f.today, end)
	part.Income = f.liquid
	part.addBills(f.bills, time.Time{}, end, f.location, time.Time{})
	cycle := f.presentCycleDays()
	days := domain.Money(daysBetween(f.today, end) + 1)
	for _, l := range f.living {
		part.addLiving(l, ceilDiv(l.amount*days, cycle), sourceEstimate)
	}
	for _, c := range f.costs {
		if !c.due.After(end) {
			part.Dated += c.amount
			part.Costs = append(part.Costs, PlanCost{Name: c.name, Amount: c.amount, Needed: c.amount, Due: c.due.Format(time.DateOnly)})
		}
	}
	rest := part.Income - part.Bills - part.Living - part.Dated
	if rest < 0 {
		part.Shortfall = -rest
		return part
	}
	part.Reserve = min(rest, max(part.Income*reservePercent/100, f.profileBuffer))
	part.ExistingGoals = min(rest-part.Reserve, f.goalsBefore)
	part.Unallocated = rest - part.Reserve - part.ExistingGoals
	return part
}

// leftover is what remains of the first part, as far as large costs need it
// that the full cycle cannot cover.
func (f planFacts) leftover(plan OnboardingPlan) domain.Money {
	if plan.First == nil {
		return 0
	}
	var needed domain.Money
	uncovered := false
	for _, c := range plan.Full.Costs {
		needed += c.Needed
		uncovered = uncovered || c.Postponed || (plan.Full.Shortfall > 0 && c.Due <= plan.Full.End)
	}
	if !uncovered {
		return 0
	}
	return min(plan.First.Unallocated, needed)
}

// setAside gives money of the first part to the costs from start on, the
// soonest first, and returns the costs with what is still missing.
func (p *PlanPart) setAside(costs []planCost, money domain.Money, start time.Time) []planCost {
	costs = slices.Clone(costs)
	slices.SortStableFunc(costs, func(a, b planCost) int { return a.due.Compare(b.due) })
	for i, c := range costs {
		given := min(money, c.amount)
		if c.due.Before(start) || given == 0 {
			continue
		}
		money -= given
		costs[i].amount -= given
		p.Dated += given
		p.Unallocated -= given
		p.Costs = append(p.Costs, PlanCost{Name: c.name, Amount: given, Needed: c.amount, Due: c.due.Format(time.DateOnly)})
	}
	return slices.DeleteFunc(costs, func(c planCost) bool { return c.amount == 0 })
}

func (f planFacts) presentCycleDays() domain.Money {
	return domain.Money(daysBetween(lastPayday(f.today, f.payday), nextPayday(f.today, f.payday)))
}

func (f planFacts) fullCycle(plan *OnboardingPlan, start, end, payday time.Time) {
	part := newPlanPart(start, end)
	since := start
	if plan.First == nil {
		since = time.Time{} // nothing else takes care of what is overdue
	} else if !f.incomeVaries {
		part.Carried = plan.First.Shortfall
	}
	part.addBills(f.bills, since, end, f.location, payday)
	// Days before the payday come on top of the month.
	early := domain.Money(max(0, daysBetween(start, payday)))
	for _, l := range f.living {
		source := sourceAnswer
		if early > 0 {
			source = sourceEstimate
		}
		part.addLiving(l, l.amount+ceilDiv(l.amount*early, f.presentCycleDays()), source)
	}

	// The costs, the soonest first: the latest is the first to be postponed.
	for _, c := range f.costs {
		if c.due.Before(start) {
			continue
		}
		part.Costs = append(part.Costs, PlanCost{Name: c.name, Amount: ceilDiv(c.amount, domain.Money(paydaysUntil(payday, c.due, f.payday))), Needed: c.amount, Due: c.due.Format(time.DateOnly)})
	}
	slices.SortStableFunc(part.Costs, func(a, b PlanCost) int { return strings.Compare(a.Due, b.Due) })
	// One that is due within the cycle cannot wait. It is needed like a bill.
	var dueNow domain.Money
	for _, c := range part.Costs {
		part.Dated += c.Amount
		if c.Due <= part.End {
			dueNow += c.Amount
		}
	}

	part.Income = *f.income
	needed := part.Carried + part.Bills + part.Living + dueNow
	if plan.First == nil {
		available := f.liquid
		if !f.incomeReceived {
			available += *f.income
		}
		// Money beyond the salary covers a shortfall, but is not there again
		// next month, so it raises nothing that repeats.
		part.Income = max(0, min(*f.income, available))
		part.Income += max(0, min(needed, available)-part.Income)
		plan.ExtraMoney = max(0, available) - part.Income
	}

	needs := part.Income - needed
	if needs < 0 {
		part.Shortfall = -needs
		plan.Warnings = append(plan.Warnings, WarnShortfall)
		needs = 0
	}
	plan.MostReserve, plan.LeastReserve = needs, min(needs, f.profileBuffer)
	part.Reserve = min(needs, max(*f.income*reservePercent/100, f.profileBuffer))
	if f.reserve != nil {
		// Safe-to-spend holds the profile's buffer whatever the plan says.
		part.Reserve = min(needs, max(*f.reserve, f.profileBuffer))
	}
	left := needs - part.Reserve
	part.ExistingGoals = min(left, f.existingGoals)
	if part.ExistingGoals < f.existingGoals && !slices.Contains(plan.Warnings, WarnGoalsDoNotFit) {
		plan.Warnings = append(plan.Warnings, WarnGoalsDoNotFit)
	}
	left -= part.ExistingGoals
	for i := len(part.Costs) - 1; i >= 0 && part.Dated-dueNow > left && part.Costs[i].Due > part.End; i-- {
		part.Dated -= part.Costs[i].Amount
		part.Costs[i].Postponed = true
	}
	if slices.ContainsFunc(part.Costs, func(c PlanCost) bool { return c.Postponed }) {
		plan.Warnings = append(plan.Warnings, WarnCostsPostponed)
	}
	plan.MostSavings = left - (part.Dated - dueNow)
	part.Savings = min(f.savings, plan.MostSavings)
	if part.Savings < f.savings {
		plan.Warnings = append(plan.Warnings, WarnSavingsLowered)
	}
	part.Unallocated = plan.MostSavings - part.Savings
	plan.Full = &part
}

func newPlanPart(start, end time.Time) PlanPart {
	return PlanPart{Start: start.Format(time.DateOnly), End: end.Format(time.DateOnly), BillLines: []PlanLine{}, LivingLines: []PlanLine{}, Costs: []PlanCost{}, start: start, end: end}
}

func (p *PlanPart) addLiving(l planLiving, amount domain.Money, source string) {
	p.Living += amount
	p.LivingLines = append(p.LivingLines, PlanLine{Name: l.name, CategoryID: l.category, Amount: amount, Source: source})
}

// addBills adds what is unpaid from since through the end. When the cycle of a
// payday is given, a monthly bill that has no due date in it counts once,
// because next to a cycle without a due date lies one with two.
func (p *PlanPart) addBills(bills []domain.RecurringBill, since, end time.Time, location *time.Location, payday time.Time) {
	for _, b := range bills {
		times := len(unpaidWithin(b, since, end, location))
		if !payday.IsZero() && b.Frequency == domain.BillMonthly && len(b.Occurrences(payday, end, location)) == 0 && !b.FirstOccurrence(location).After(end) {
			times++
		}
		if times == 0 {
			continue
		}
		amount := b.Amount * domain.Money(times)
		p.Bills += amount
		p.BillLines = append(p.BillLines, PlanLine{Name: b.Name, CategoryID: b.CategoryID, Amount: amount, Source: sourceAnswer})
	}
}

func unpaidWithin(b domain.RecurringBill, from, through time.Time, location *time.Location) []time.Time {
	return slices.DeleteFunc(b.UnpaidOccurrences(through, location), func(due time.Time) bool { return due.Before(from) })
}

// paydaysUntil counts first and the paydays after it, through the date.
func paydaysUntil(first, date time.Time, day int) int {
	count := 1
	for p := nextPayday(first, day); !p.After(date); p = nextPayday(p, day) {
		count++
	}
	return count
}

func laterOf(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

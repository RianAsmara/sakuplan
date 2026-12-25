package application

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// OnboardingService turns a user's answers into a first plan (ONB-001 to
// ONB-006). Answers are neither stored nor logged; applying stores the records
// they stand for.
type OnboardingService struct {
	users      domain.UserRepository
	accounts   domain.AccountRepository
	categories domain.CategoryRepository
	budgets    domain.BudgetRepository
	bills      domain.BillRepository
	goals      domain.GoalRepository
	audits     domain.AuditRepository
	newAccount *AccountService
	newBill    *BillService
	newGoal    *GoalService
	uow        ports.UnitOfWork
	clock      ports.Clock
	ids        ports.IDGenerator
}

func NewOnboardingService(users domain.UserRepository, accounts domain.AccountRepository, categories domain.CategoryRepository, budgets domain.BudgetRepository, bills domain.BillRepository, goals domain.GoalRepository, audits domain.AuditRepository, newAccount *AccountService, newBill *BillService, newGoal *GoalService, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *OnboardingService {
	return &OnboardingService{users: users, accounts: accounts, categories: categories, budgets: budgets, bills: bills, goals: goals, audits: audits, newAccount: newAccount, newBill: newBill, newGoal: newGoal, uow: uow, clock: clock, ids: ids}
}

// OnboardingAnswers holds what the user entered. Dates are YYYY-MM-DD. Records
// the user already has are added by the service and must not be repeated here.
// A null income, bills or living means "belum yakin"; an empty list means none.
type OnboardingAnswers struct {
	Payday int `json:"payday"`
	// NextIncomeOn is empty when the money comes on the payday.
	NextIncomeOn string `json:"next_income_on"`
	// IncomeReceived tells that the money of a payday today or within a week is
	// in already. It counts at no other time.
	IncomeReceived bool                `json:"income_received"`
	IncomeVaries   bool                `json:"income_varies"`
	Income         *domain.Money       `json:"income"`
	Accounts       []OnboardingAccount `json:"accounts"`
	Bills          []OnboardingBill    `json:"bills"`
	// BillsUnsure keeps the given bills while others are not known yet.
	BillsUnsure bool               `json:"bills_unsure"`
	Living      []OnboardingLiving `json:"living"`
	SavingGoal  *OnboardingGoal    `json:"saving_goal"`
	LargeCosts  []OnboardingCost   `json:"large_costs"`
	// Savings is what the user chooses to save per cycle.
	Savings domain.Money `json:"savings"`
	// Reserve replaces the calculated reserve of the full cycle.
	Reserve *domain.Money `json:"reserve"`
	// UseLeftover sets money left before the payday aside for large costs that
	// are not covered.
	UseLeftover bool `json:"use_leftover"`
}

type OnboardingAccount struct {
	// Ref names the account within the request, for its bills.
	Ref       string             `json:"ref"`
	Name      string             `json:"name"`
	Type      domain.AccountType `json:"type"`
	Balance   domain.Money       `json:"balance"`
	Spendable bool               `json:"spendable"`
}

type OnboardingBill struct {
	Name       string       `json:"name"`
	Amount     domain.Money `json:"amount"`
	DueDay     int          `json:"due_day"`
	CategoryID string       `json:"category_id"`
	// Account is the ID of an account or the Ref of a new one.
	Account string `json:"account"`
	// FirstDueDate is the oldest due date that is not paid yet.
	FirstDueDate string `json:"first_due_date"`
}

type OnboardingLiving struct {
	Name       string       `json:"name"`
	CategoryID string       `json:"category_id"`
	Amount     domain.Money `json:"amount"`
}

type OnboardingGoal struct {
	// GoalID continues a goal that has no commitment yet. Its name, what is
	// still missing and its date then come from the record.
	GoalID string `json:"goal_id,omitempty"`
	Name   string `json:"name"`
	// TargetAmount may be null: one month of bills and living costs.
	TargetAmount *domain.Money `json:"target_amount"`
	TargetDate   string        `json:"target_date"`
}

type OnboardingCost struct {
	// GoalID is as in OnboardingGoal.
	GoalID string `json:"goal_id,omitempty"`
	Name   string `json:"name"`
	// Amount is what is still missing.
	Amount domain.Money `json:"amount"`
	Date   string       `json:"date"`
}

type OnboardingPreview struct {
	OnboardingPlan
	// Goal is the saving goal with its target worked out, or nil.
	Goal *PreviewGoal `json:"saving_goal"`
	// Replaces lists active budgets in the same days. They are closed.
	Replaces []ReplacedBudget `json:"replaces"`
	// PreviewID changes with any figure, also when the day or a balance does.
	PreviewID string `json:"preview_id"`
	NeedsOK   bool   `json:"needs_acknowledgement"`
}

type PreviewGoal struct {
	Name         string       `json:"name"`
	TargetAmount domain.Money `json:"target_amount"`
	Source       string       `json:"source"`
	// PerCycle would reach the target by its date. It is 0 without a date.
	PerCycle domain.Money `json:"per_cycle"`
}

type ReplacedBudget struct {
	ID    string `json:"id"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type ApplyOnboardingInput struct {
	Answers              OnboardingAnswers `json:"answers"`
	PreviewID            string            `json:"preview_id"`
	AcknowledgeShortfall bool              `json:"acknowledge_shortfall"`
	ReplaceBudgets       bool              `json:"replace_budgets"`
	IdempotencyKey       string            `json:"-"`
}

const (
	// maxPlanAmount keeps every sum in the plan far from an overflow.
	maxPlanAmount = domain.Money(10_000_000_000_000)
	maxPlanItems  = 50
	// maxCostDays is ten years, plenty for a cost to save for.
	maxCostDays = 3660
)

// Preview calculates the plan and stores nothing (ONB-003).
func (s *OnboardingService) Preview(ctx context.Context, userID string, answers OnboardingAnswers) (OnboardingPreview, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return OnboardingPreview{}, err
	}
	if user.Onboarding.Status == domain.OnboardingCompleted {
		return OnboardingPreview{}, domain.ErrConflict
	}
	return s.preview(ctx, user, answers)
}

func (s *OnboardingService) preview(ctx context.Context, user domain.User, answers OnboardingAnswers) (OnboardingPreview, error) {
	answers, err := s.withKnownGoals(ctx, user, answers)
	if err != nil {
		return OnboardingPreview{}, err
	}
	facts, err := s.facts(ctx, user, answers)
	if err != nil {
		return OnboardingPreview{}, err
	}
	plan, err := planOnboarding(facts)
	if err != nil {
		return OnboardingPreview{}, err
	}
	out := OnboardingPreview{OnboardingPlan: plan, Replaces: []ReplacedBudget{}, NeedsOK: plan.Deficit()}
	if g := answers.SavingGoal; g != nil {
		if out.Goal, err = previewGoal(*g, plan, facts); err != nil {
			return OnboardingPreview{}, err
		}
	}
	if plan.Full != nil {
		budgets, listErr := s.budgets.List(ctx, user.ID)
		if listErr != nil {
			return OnboardingPreview{}, listErr
		}
		for _, b := range budgets {
			start, end := domain.CalendarDate(b.StartDate), domain.CalendarDate(b.EndDate)
			if b.Status == domain.BudgetActive && !end.Before(facts.today) && !start.After(plan.Full.end) {
				out.Replaces = append(out.Replaces, ReplacedBudget{ID: b.ID, Start: start.Format(time.DateOnly), End: end.Format(time.DateOnly)})
			}
		}
	}
	out.PreviewID, err = canonicalHash(out)
	return out, err
}

// withKnownGoals fills in the goals that are continued. Only an active goal that
// asks for nothing yet can be: the others are in the plan already.
func (s *OnboardingService) withKnownGoals(ctx context.Context, user domain.User, in OnboardingAnswers) (OnboardingAnswers, error) {
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return in, err
	}
	seen := map[string]bool{}
	find := func(id string) (domain.SavingGoal, domain.Money, error) {
		g, getErr := s.goals.Get(ctx, user.ID, id)
		if getErr != nil {
			return g, 0, getErr
		}
		saved, getErr := s.goals.ContributedTotal(ctx, user.ID, id)
		if getErr != nil {
			return g, 0, getErr
		}
		if seen[id] || g.Status != domain.GoalActive || g.MonthlyCommitment != 0 || saved >= g.TargetAmount {
			return g, 0, domain.ErrConflict
		}
		seen[id] = true
		return g, g.TargetAmount - saved, nil
	}
	if in.SavingGoal != nil && in.SavingGoal.GoalID != "" {
		g, missing, findErr := find(in.SavingGoal.GoalID)
		if findErr != nil {
			return in, findErr
		}
		in.SavingGoal = &OnboardingGoal{GoalID: g.ID, Name: g.Name, TargetAmount: &missing}
		if date := g.TargetDate.Format(time.DateOnly); !g.TargetDate.IsZero() {
			// A date that has passed says nothing about the pace any more.
			if _, dateErr := planDate(date, domain.CalendarDate(now), maxCostDays); dateErr == nil {
				in.SavingGoal.TargetDate = date
			}
		}
	}
	in.LargeCosts = slices.Clone(in.LargeCosts)
	for i, c := range in.LargeCosts {
		if c.GoalID == "" {
			continue
		}
		g, missing, findErr := find(c.GoalID)
		if findErr != nil {
			return in, findErr
		}
		in.LargeCosts[i] = OnboardingCost{GoalID: g.ID, Name: g.Name, Amount: missing, Date: g.TargetDate.Format(time.DateOnly)}
	}
	return in, nil
}

func previewGoal(g OnboardingGoal, plan OnboardingPlan, facts planFacts) (*PreviewGoal, error) {
	out := &PreviewGoal{Name: strings.TrimSpace(g.Name), TargetAmount: plan.OneMonth, Source: sourceEstimate}
	if g.TargetAmount != nil {
		out.TargetAmount, out.Source = *g.TargetAmount, sourceAnswer
	}
	if facts.savings > 0 && plan.Full != nil && plan.Full.Savings > out.TargetAmount {
		return nil, domain.ErrInvalidInput
	}
	if plan.Full != nil && g.TargetDate != "" {
		date, err := planDate(g.TargetDate, facts.today, maxCostDays)
		if err != nil {
			return nil, err
		}
		if !date.Before(plan.goalsStart) {
			out.PerCycle = ceilDiv(out.TargetAmount, domain.Money(paydaysUntil(plan.goalsStart, date, facts.payday)))
		}
	}
	return out, nil
}

// facts checks the answers and adds what the user already has.
func (s *OnboardingService) facts(ctx context.Context, user domain.User, in OnboardingAnswers) (planFacts, error) {
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return planFacts{}, err
	}
	today := domain.CalendarDate(now)
	// Savings without a goal would be held only as long as the budget runs.
	if (in.Savings > 0 && in.SavingGoal == nil) || in.Payday < 1 || in.Payday > 31 || len(in.Accounts) > maxPlanItems || len(in.Bills) > maxPlanItems || len(in.Living) > maxPlanItems || len(in.LargeCosts) > maxPlanItems || !planAmount(in.Savings, 0) {
		return planFacts{}, domain.ErrInvalidInput
	}
	for _, amount := range []*domain.Money{in.Income, in.Reserve} {
		if amount != nil && !planAmount(*amount, 0) {
			return planFacts{}, domain.ErrInvalidInput
		}
	}
	f := planFacts{today: today, location: now.Location(), payday: in.Payday, incomeReceived: in.IncomeReceived, incomeVaries: in.IncomeVaries, income: in.Income, profileBuffer: user.MinimumBuffer, savings: in.Savings, reserve: in.Reserve, useLeftover: in.UseLeftover}
	if in.NextIncomeOn != "" {
		if f.nextIncome, err = planDate(in.NextIncomeOn, today, 60); err != nil {
			return planFacts{}, err
		}
	}
	accountIDs, err := s.accountFacts(ctx, user.ID, in.Accounts, &f)
	if err != nil {
		return planFacts{}, err
	}
	categories, err := s.categories.List(ctx, user.ID, domain.CategoryExpense, false)
	if err != nil {
		return planFacts{}, err
	}
	usable := func(id string) bool {
		return slices.ContainsFunc(categories, func(c domain.Category) bool { return c.ID == id })
	}

	existing, err := s.bills.List(ctx, user.ID, true)
	if err != nil {
		return planFacts{}, err
	}
	if f.billsUnsure = in.BillsUnsure; in.Bills != nil {
		f.bills = append([]domain.RecurringBill{}, existing...)
	}
	for _, b := range in.Bills {
		first, dateErr := time.Parse(time.DateOnly, b.FirstDueDate)
		if dateErr != nil || !planName(b.Name) || !planAmount(b.Amount, 1) || b.DueDay < 1 || b.DueDay > 31 || !usable(b.CategoryID) || !accountIDs[b.Account] {
			return planFacts{}, domain.ErrInvalidInput
		}
		if !first.Equal(domain.DateWithClampedDay(first.Year(), first.Month(), b.DueDay)) || first.Before(today.AddDate(0, 0, -maxFirstDueDays)) || first.After(today.AddDate(0, 0, maxFirstDueDays)) {
			return planFacts{}, domain.ErrInvalidInput
		}
		f.bills = append(f.bills, domain.RecurringBill{Name: strings.TrimSpace(b.Name), Amount: b.Amount, DueDay: b.DueDay, Frequency: domain.BillMonthly, CategoryID: b.CategoryID, Active: true, CreatedAt: now, FirstDueDate: first})
	}
	for _, b := range f.bills {
		if b.Amount > maxPlanAmount {
			return planFacts{}, domain.ErrInvalidInput
		}
	}

	if in.Living != nil {
		f.living = []planLiving{}
	}
	for _, l := range in.Living {
		if !planName(l.Name) || !planAmount(l.Amount, 0) || !usable(l.CategoryID) {
			return planFacts{}, domain.ErrInvalidInput
		}
		f.living = append(f.living, planLiving{name: strings.TrimSpace(l.Name), category: l.CategoryID, amount: l.Amount})
	}
	return f, s.goalFacts(ctx, user.ID, in, &f)
}

// accountFacts fills in the money in hand. It returns the names a bill may give
// for its account.
func (s *OnboardingService) accountFacts(ctx context.Context, userID string, in []OnboardingAccount, f *planFacts) (map[string]bool, error) {
	existing, err := s.accounts.List(ctx, userID, false)
	if err != nil {
		return nil, err
	}
	known, names := map[string]bool{}, map[string]bool{}
	for _, a := range existing {
		known[a.ID], names[strings.ToLower(a.Name)] = true, true
	}
	if f.liquid, err = s.accounts.LiquidBalance(ctx, userID); err != nil {
		return nil, err
	}
	if f.liquid > maxPlanAmount || f.liquid < -maxPlanAmount {
		return nil, domain.ErrInvalidInput
	}
	for _, a := range in {
		name := strings.ToLower(strings.TrimSpace(a.Name))
		if a.Ref == "" || known[a.Ref] || !planName(a.Name) || !planAmount(a.Balance, 0) || !validAccountType(a.Type) {
			return nil, domain.ErrInvalidInput
		}
		if names[name] {
			return nil, domain.ErrConflict
		}
		known[a.Ref], names[name] = true, true
		if a.Spendable {
			f.liquid += a.Balance
		}
	}
	f.hasAccount = len(known) > 0
	return known, nil
}

func (s *OnboardingService) goalFacts(ctx context.Context, userID string, in OnboardingAnswers, f *planFacts) error {
	goals, err := s.goals.List(ctx, userID, false)
	if err != nil {
		return err
	}
	names := map[string]bool{}
	_, _, cycleEnd, err := onboardingCycle(f.today, f.nextIncome, f.incomeReceived, f.payday)
	if err != nil {
		return err
	}
	// As safe-to-spend counts it, with the payday the user gives now.
	thisCycle, err := s.goals.SpendableByGoal(ctx, userID, startOfDateIn(lastPayday(f.today, f.payday), f.location))
	if err != nil {
		return err
	}
	for _, g := range goals {
		if g.Status != domain.GoalArchived {
			names[strings.ToLower(g.Name)] = true
		}
		if g.Status != domain.GoalActive || domain.CalendarDate(g.CommitmentStartsOn).After(cycleEnd) {
			continue
		}
		contributed, sumErr := s.goals.ContributedTotal(ctx, userID, g.ID)
		if sumErr != nil {
			return sumErr
		}
		missing := g.TargetAmount - contributed
		f.existingGoals += max(0, min(g.MonthlyCommitment, missing))
		if !domain.CalendarDate(g.CommitmentStartsOn).After(f.today) {
			f.goalsBefore += max(0, min(g.MonthlyCommitment-thisCycle[g.ID], missing))
		}
		if f.existingGoals > maxPlanAmount {
			return domain.ErrInvalidInput
		}
	}
	add := func(name, goalID string) error {
		key := strings.ToLower(strings.TrimSpace(name))
		if !planName(name) {
			return domain.ErrInvalidInput
		}
		if names[key] && goalID == "" {
			return domain.ErrConflict
		}
		names[key] = true
		return nil
	}
	if g := in.SavingGoal; g != nil {
		if g.TargetAmount != nil && !planAmount(*g.TargetAmount, 1) {
			return domain.ErrInvalidInput
		}
		if g.TargetDate != "" {
			if _, err = planDate(g.TargetDate, f.today, maxCostDays); err != nil {
				return err
			}
		}
		if err = add(g.Name, g.GoalID); err != nil {
			return err
		}
	}
	for _, c := range in.LargeCosts {
		due, dateErr := planDate(c.Date, f.today, maxCostDays)
		if dateErr != nil || !planAmount(c.Amount, 1) {
			return domain.ErrInvalidInput
		}
		if err = add(c.Name, c.GoalID); err != nil {
			return err
		}
		f.costs = append(f.costs, planCost{name: strings.TrimSpace(c.Name), amount: c.Amount, due: due})
	}
	return nil
}

func planAmount(amount, least domain.Money) bool { return amount >= least && amount <= maxPlanAmount }

func planName(name string) bool {
	name = strings.TrimSpace(name)
	return name != "" && len(name) <= 100
}

// planDate parses a date from today on.
func planDate(raw string, today time.Time, maxDays int) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, raw)
	if err != nil || date.Before(today) || daysBetween(today, date) > maxDays {
		return time.Time{}, domain.ErrInvalidInput
	}
	return date, nil
}

// Skip leaves the onboarding for later (ONB-001). It has no effect once the
// onboarding is completed.
func (s *OnboardingService) Skip(ctx context.Context, userID string) (domain.User, error) {
	var user domain.User
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		var err error
		if user, err = s.users.GetForUpdate(txctx, userID); err != nil || user.Onboarding.Status != domain.OnboardingPending {
			return err
		}
		user.Onboarding.Status = domain.OnboardingSkipped
		return s.users.SetOnboarding(txctx, userID, user.Onboarding, s.clock.Now())
	})
	return user, err
}

// Apply stores the plan the user saw, all of it or nothing (ONB-004). It
// returns ErrConflict when the figures are no longer the ones of that preview,
// when a shortfall or a replaced budget was not confirmed, and when the
// onboarding was completed before.
//
// A plan that is not complete stores the records and makes no budget. It leaves
// the onboarding open, to be completed with what was stored.
func (s *OnboardingService) Apply(ctx context.Context, userID string, in ApplyOnboardingInput) (domain.User, error) {
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	if !validIdempotencyKey(in.IdempotencyKey) {
		return domain.User{}, domain.ErrInvalidInput
	}
	hash, hashErr := canonicalHash(in)
	if hashErr != nil {
		return domain.User{}, hashErr
	}
	var out domain.User
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		// The lock makes a second request wait and then find the first one done.
		user, err := s.users.GetForUpdate(txctx, userID)
		if err != nil {
			return err
		}
		if done := user.Onboarding; done.Status == domain.OnboardingCompleted || (done.Status == domain.OnboardingIncomplete && done.Key == in.IdempotencyKey) {
			switch {
			case done.Key != in.IdempotencyKey:
				return domain.ErrConflict
			case done.RequestHash != hash:
				return domain.ErrIdempotencyConflict
			}
			out = user
			return nil
		}
		preview, err := s.preview(txctx, user, in.Answers)
		if err != nil {
			return err
		}
		if preview.PreviewID != in.PreviewID || (preview.NeedsOK && !in.AcknowledgeShortfall) || (len(preview.Replaces) > 0 && !in.ReplaceBudgets) {
			return domain.ErrConflict
		}
		answers, err := s.withKnownGoals(txctx, user, in.Answers)
		if err != nil {
			return err
		}
		if err = s.store(txctx, &user, answers, preview); err != nil {
			return err
		}
		now := s.clock.Now()
		status, action := domain.OnboardingCompleted, "onboarding.completed"
		if len(preview.Missing) > 0 {
			status, action = domain.OnboardingIncomplete, "onboarding.stored_incomplete"
		}
		if err = s.users.SetOnboarding(txctx, userID, domain.OnboardingState{Status: status, Key: in.IdempotencyKey, RequestHash: hash}, now); err != nil {
			return err
		}
		actions := []string{action}
		if preview.NeedsOK {
			actions = append(actions, "budget.shortfall_acknowledged")
		}
		for _, action := range actions {
			if err = s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: action, TargetType: "user", TargetID: userID, OccurredAt: now}); err != nil {
				return err
			}
		}
		out, err = s.users.GetByID(txctx, userID)
		return err
	})
	if err != nil {
		return domain.User{}, err
	}
	return out, nil
}

func (s *OnboardingService) store(ctx context.Context, user *domain.User, in OnboardingAnswers, preview OnboardingPreview) error {
	now := s.clock.Now()
	user.Payday, user.UpdatedAt = in.Payday, now
	var err error
	if *user, err = s.users.UpdateProfile(ctx, *user); err != nil {
		return err
	}
	accounts := map[string]string{}
	for _, a := range in.Accounts {
		created, createErr := s.newAccount.Create(ctx, user.ID, CreateAccountInput{Name: a.Name, Type: a.Type, Currency: user.Currency, InitialBalance: a.Balance, Spendable: a.Spendable})
		if createErr != nil {
			return createErr
		}
		accounts[a.Ref] = created.ID
	}
	for _, b := range in.Bills {
		first, dateErr := time.Parse(time.DateOnly, b.FirstDueDate)
		if dateErr != nil {
			return domain.ErrInvalidInput
		}
		account := b.Account
		if id, isNew := accounts[account]; isNew {
			account = id
		}
		if _, err = s.newBill.Create(ctx, *user, domain.RecurringBill{Name: b.Name, Amount: b.Amount, DueDay: b.DueDay, CategoryID: b.CategoryID, AccountID: account, FirstDueDate: first, ReminderDays: onboardingReminderDays}); err != nil {
			return err
		}
	}
	if err = s.storeGoals(ctx, *user, in, preview); err != nil {
		return err
	}
	for _, b := range preview.Replaces {
		if err = s.budgets.Close(ctx, user.ID, b.ID, now); err != nil {
			return err
		}
	}
	for _, part := range []*PlanPart{preview.First, preview.Full} {
		if part == nil {
			continue
		}
		if _, err = s.budgets.Create(ctx, s.budgetOf(user.ID, *part, now)); err != nil {
			return err
		}
	}
	return nil
}

const onboardingReminderDays = 3

// budgetOf writes a period as an active budget. Bills are not part of it: they
// are reserved as bills.
func (s *OnboardingService) budgetOf(userID string, part PlanPart, now time.Time) domain.BudgetPeriod {
	b := domain.BudgetPeriod{ID: s.ids.New(), UserID: userID, StartDate: part.start, EndDate: part.end, ExpectedIncome: max(part.Income, 0), SavingsCommitment: part.ExistingGoals + part.Dated + part.Savings, MinimumBuffer: part.Reserve, Status: domain.BudgetActive, Source: domain.BudgetRuleBased, CreatedAt: now, UpdatedAt: now}
	amounts := map[string]domain.Money{}
	for _, l := range part.LivingLines {
		if _, seen := amounts[l.CategoryID]; !seen {
			b.Allocations = append(b.Allocations, domain.BudgetAllocation{ID: s.ids.New(), BudgetPeriodID: b.ID, CategoryID: l.CategoryID})
		}
		amounts[l.CategoryID] += l.Amount
	}
	for i := range b.Allocations {
		b.Allocations[i].Amount = amounts[b.Allocations[i].CategoryID]
	}
	return b
}

// storeGoals adds the saving goal and one goal per large cost. A cost due
// before the payday is asked for in full from today, the others per cycle.
func (s *OnboardingService) storeGoals(ctx context.Context, user domain.User, in OnboardingAnswers, preview OnboardingPreview) error {
	if g := preview.Goal; g != nil && g.TargetAmount > 0 {
		goal := domain.SavingGoal{Name: g.Name, TargetAmount: g.TargetAmount, CommitmentStartsOn: preview.goalsStart}
		if preview.Full != nil {
			goal.MonthlyCommitment = preview.Full.Savings
		}
		if in.SavingGoal.TargetDate != "" {
			date, err := time.Parse(time.DateOnly, in.SavingGoal.TargetDate)
			if err != nil {
				return domain.ErrInvalidInput
			}
			goal.TargetDate = date
		}
		if err := s.storeGoal(ctx, user, in.SavingGoal.GoalID, goal); err != nil {
			return err
		}
	}
	perCycle := map[string]domain.Money{}
	for _, part := range []*PlanPart{preview.First, preview.Full} {
		if part == nil {
			continue
		}
		for _, c := range part.Costs {
			perCycle[c.Name] = c.Amount
			if c.Postponed {
				perCycle[c.Name] = 0
			}
		}
	}
	for _, c := range in.LargeCosts {
		name := strings.TrimSpace(c.Name)
		date, err := time.Parse(time.DateOnly, c.Date)
		if err != nil {
			return domain.ErrInvalidInput
		}
		starts := preview.goalsStart
		if date.Before(starts) {
			starts = time.Time{} // today
		}
		if err = s.storeGoal(ctx, user, c.GoalID, domain.SavingGoal{Name: name, TargetAmount: c.Amount, TargetDate: date, MonthlyCommitment: perCycle[name], CommitmentStartsOn: starts}); err != nil {
			return err
		}
	}
	return nil
}

// storeGoal adds a goal, or gives the one that is continued its commitment. The
// target and the date of that one stay.
func (s *OnboardingService) storeGoal(ctx context.Context, user domain.User, id string, planned domain.SavingGoal) error {
	if id == "" {
		_, err := s.newGoal.Create(ctx, user, planned)
		return err
	}
	now, err := inUserTimezone(user, s.clock.Now())
	if err != nil {
		return err
	}
	g, err := s.goals.Get(ctx, user.ID, id)
	if err != nil {
		return err
	}
	if planned.CommitmentStartsOn.IsZero() {
		planned.CommitmentStartsOn = now
	}
	g.MonthlyCommitment, g.CommitmentStartsOn, g.UpdatedAt = planned.MonthlyCommitment, domain.CalendarDate(planned.CommitmentStartsOn), now
	_, err = s.goals.Update(ctx, g)
	return err
}

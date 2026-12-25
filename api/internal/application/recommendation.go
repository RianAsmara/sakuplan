package application

import (
	"context"
	"sort"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// defaultCategoryWeights shares out what is left after bills, savings and
// buffer. Keys are the default expense categories seeded by migration 00001.
//
// Bills (Tagihan) get nothing here: fixed bills are already set aside before
// anything is shared out, and an allocation on top would reserve them twice.
// Education had no weight of its own and is treated like health.
var defaultCategoryWeights = map[string]int{
	"00000000-0000-4000-8000-000000000101": 40, // Makanan dan Minuman: food
	"00000000-0000-4000-8000-000000000102": 20, // Transportasi: transport
	"00000000-0000-4000-8000-000000000103": 0,  // Tagihan
	"00000000-0000-4000-8000-000000000104": 20, // Tempat Tinggal: household
	"00000000-0000-4000-8000-000000000105": 10, // Kesehatan: health
	"00000000-0000-4000-8000-000000000106": 10, // Pendidikan
	"00000000-0000-4000-8000-000000000107": 10, // Hiburan: lifestyle
	// Not everybody has these. Whoever does says so in the onboarding.
	"00000000-0000-4000-8000-000000000108": 0, // Anak
	"00000000-0000-4000-8000-000000000109": 0, // Keluarga
	instalmentCategory:                     0,
}

// customCategoryWeight applies to categories the user added, whose purpose is
// unknown. It is the smallest weight a default category gets.
const customCategoryWeight = 10

type RecommendationService struct {
	categories domain.CategoryRepository
	bills      domain.BillRepository
	clock      ports.Clock
}

func NewRecommendationService(categories domain.CategoryRepository, bills domain.BillRepository, clock ports.Clock) *RecommendationService {
	return &RecommendationService{categories: categories, bills: bills, clock: clock}
}

// Recommend fills in what the client left out and generates a recommendation.
// A nil fixedBills stands for the active bills due in the user's current month,
// and empty category weights for the user's own expense categories.
func (s *RecommendationService) Recommend(ctx context.Context, user domain.User, in domain.RecommendationInput, fixedBills *domain.Money) (domain.Recommendation, error) {
	if fixedBills != nil {
		in.FixedBills = *fixedBills
	} else {
		now, err := inUserTimezone(user, s.clock.Now())
		if err != nil {
			return domain.Recommendation{}, err
		}
		bills, err := s.bills.List(ctx, user.ID, true)
		if err != nil {
			return domain.Recommendation{}, err
		}
		first, last := monthDates(now)
		if in.FixedBills, err = billsDue(bills, first, last, now.Location()); err != nil {
			return domain.Recommendation{}, err
		}
	}
	if len(in.CategoryWeights) == 0 {
		categories, err := s.categories.List(ctx, user.ID, domain.CategoryExpense, false)
		if err != nil {
			return domain.Recommendation{}, err
		}
		in.CategoryWeights = make(map[string]int, len(categories))
		for _, category := range categories {
			weight, known := defaultCategoryWeights[category.ID]
			if !known {
				weight = customCategoryWeight
			}
			in.CategoryWeights[category.ID] = weight
		}
	}
	return s.Generate(in)
}

// Generate is the deterministic engine. Fixed bills, debt, buffer, savings,
// allocations and the unallocated rest always add up to the expected income.
// Without category weights everything not locked stays unallocated.
func (s *RecommendationService) Generate(in domain.RecommendationInput) (domain.Recommendation, error) {
	if in.ExpectedIncome <= 0 || in.FixedBills < 0 || in.DebtPayments < 0 || in.RequestedSavings < 0 || in.MinimumBuffer < 0 || in.Dependants < 0 {
		return domain.Recommendation{}, domain.ErrInvalidInput
	}
	mandatory, ok := addNonNegativeMoney(in.FixedBills, in.DebtPayments, in.MinimumBuffer)
	if !ok {
		return domain.Recommendation{}, domain.ErrInvalidInput
	}
	available := in.ExpectedIncome - mandatory
	if available < 0 {
		return domain.Recommendation{Mode: in.Mode, FixedBills: in.FixedBills, MinimumBuffer: in.MinimumBuffer, Unallocated: available, Warnings: []string{"MANDATORY_OBLIGATIONS_EXCEED_INCOME"}, ReasonCodes: []string{"PROTECT_MANDATORY_OBLIGATIONS"}}, nil
	}
	savingsRate := int64(20)
	switch in.Mode {
	case domain.RecommendationConservative:
		savingsRate = 30
	case domain.RecommendationFlexible:
		savingsRate = 10
	case domain.RecommendationBalanced, "":
		in.Mode = domain.RecommendationBalanced
	default:
		return domain.Recommendation{}, domain.ErrInvalidInput
	}
	savings := proportionalMoney(available, savingsRate, 100)
	if in.RequestedSavings > savings {
		savings = in.RequestedSavings
	}
	if savings > available {
		savings = available
	}
	spendable := available - savings
	allocs := map[string]domain.Money{}
	lockedTotal := domain.Money(0)
	for key, value := range in.LockedAllocations {
		if key == "" || value < 0 {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		next, valid := addNonNegativeMoney(lockedTotal, value)
		if !valid {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		allocs[key] = value
		lockedTotal = next
	}
	if lockedTotal > spendable {
		return domain.Recommendation{}, domain.ErrBudgetOverallocated
	}
	remaining := spendable - lockedTotal
	weights := in.CategoryWeights
	unlockedKeys := make([]string, 0, len(weights))
	var totalWeight int64
	for key, weight := range weights {
		if key == "" || weight < 0 || weight > 10_000 {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		if weight == 0 {
			continue
		}
		if _, locked := allocs[key]; locked {
			continue
		}
		if totalWeight > 1_000_000-int64(weight) {
			return domain.Recommendation{}, domain.ErrInvalidInput
		}
		unlockedKeys = append(unlockedKeys, key)
		totalWeight += int64(weight)
	}
	sort.Strings(unlockedKeys)
	allocated := domain.Money(0)
	for i, k := range unlockedKeys {
		amount := domain.Money(0)
		if totalWeight > 0 {
			amount = proportionalMoney(remaining, int64(weights[k]), totalWeight)
		}
		if i == len(unlockedKeys)-1 {
			amount = remaining - allocated
		}
		allocs[k] = amount
		allocated += amount
	}
	return domain.Recommendation{Mode: in.Mode, FixedBills: in.FixedBills, SavingsCommitment: savings, MinimumBuffer: in.MinimumBuffer, Allocations: allocs, Unallocated: spendable - lockedTotal - allocated, ReasonCodes: []string{"MODE_BASED_SAVINGS_RATE", "PROTECT_FIXED_BILLS", "PROTECT_MINIMUM_BUFFER"}}, nil
}

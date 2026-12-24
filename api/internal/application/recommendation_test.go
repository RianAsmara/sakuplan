package application_test

import (
	"context"
	"errors"
	"maps"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/testkit"
)

func TestRecommendFillsInBillsAndCategories(t *testing.T) {
	const prefix = "00000000-0000-4000-8000-000000000"
	now := time.Date(2026, 7, 31, 17, 30, 0, 0, time.UTC) // 1 August in Jakarta
	created := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	user := domain.User{ID: "u1", Timezone: "Asia/Jakarta"}
	bills := &testkit.Bills{Items: []domain.RecurringBill{
		{ID: "kos", UserID: "u1", Amount: 900_000, DueDay: 31, Active: true, CreatedAt: created},
		{ID: "internet", UserID: "u1", Amount: 100_000, DueDay: 1, Active: true, CreatedAt: created},
		{ID: "stopped", UserID: "u1", Amount: 5_000, DueDay: 2, CreatedAt: created},
		{ID: "theirs", UserID: "u2", Amount: 7_000, DueDay: 2, Active: true, CreatedAt: created},
	}}
	zero, given := domain.Money(0), domain.Money(400_000)
	defaults := map[string]domain.Category{}
	for _, id := range []string{"101", "102", "103", "104", "105", "106", "107"} {
		defaults[prefix+id] = domain.Category{ID: prefix + id, Kind: domain.CategoryExpense, IsDefault: true}
	}

	// Income 5.000.000, no buffer, balanced mode saves 20%.
	cases := []struct {
		name       string
		fixedBills *domain.Money
		custom     bool
		weights    map[string]int
		wantBills  domain.Money
		want       map[string]domain.Money
	}{
		// 5.000.000 - 1.000.000 bills = 4.000.000, minus 800.000 savings leaves
		// 3.200.000 over 110 points: 29.090,909 a point, and the last category
		// takes the 3 rupiah left over by rounding down.
		{"nothing given", nil, false, nil, 1_000_000, map[string]domain.Money{
			prefix + "101": 1_163_636, prefix + "102": 581_818, prefix + "104": 581_818, prefix + "105": 290_909, prefix + "106": 290_909, prefix + "107": 290_910}},
		// 5.000.000 - 1.000.000 savings = 4.000.000 over 110 points.
		{"zero bills given is not the same as omitted", &zero, false, nil, 0, map[string]domain.Money{
			prefix + "101": 1_454_545, prefix + "102": 727_272, prefix + "104": 727_272, prefix + "105": 363_636, prefix + "106": 363_636, prefix + "107": 363_639}},
		// 5.000.000 - 400.000 = 4.600.000, minus 920.000 leaves 3.680.000.
		{"given weights are used as they are", &given, true, map[string]int{prefix + "101": 3, "custom": 1}, 400_000, map[string]domain.Money{
			prefix + "101": 2_760_000, "custom": 920_000}},
		// 3.200.000 over 120 points: 26.666,67 a point.
		{"a custom category takes part", nil, true, nil, 1_000_000, map[string]domain.Money{
			prefix + "101": 1_066_666, prefix + "102": 533_333, prefix + "104": 533_333, prefix + "105": 266_666, prefix + "106": 266_666, prefix + "107": 266_666, "custom": 266_670}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			categories := testkit.NewCategories()
			maps.Copy(categories.ByID, defaults)
			categories.ByID["salary"] = domain.Category{ID: "salary", Kind: domain.CategoryIncome}
			categories.ByID["theirs"] = domain.Category{ID: "theirs", UserID: "u2", Kind: domain.CategoryExpense}
			categories.ByID["archived"] = domain.Category{ID: "archived", UserID: "u1", Kind: domain.CategoryExpense, ArchivedAt: &now}
			if tt.custom {
				categories.ByID["custom"] = domain.Category{ID: "custom", UserID: "u1", Kind: domain.CategoryExpense}
			}
			svc := application.NewRecommendationService(categories, bills, testkit.Clock{Time: now})
			got, err := svc.Recommend(context.Background(), user, domain.RecommendationInput{ExpectedIncome: 5_000_000, Mode: domain.RecommendationBalanced, CategoryWeights: tt.weights}, tt.fixedBills)
			if err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(got.Allocations, tt.want) {
				t.Errorf("allocations: got %v, want %v", got.Allocations, tt.want)
			}
			if got.FixedBills != tt.wantBills {
				t.Errorf("fixed bills: got %d, want %d", got.FixedBills, tt.wantBills)
			}
			total := got.FixedBills + got.SavingsCommitment + got.MinimumBuffer + got.Unallocated
			for _, amount := range got.Allocations {
				total += amount
			}
			if total != 5_000_000 || got.Unallocated != 0 {
				t.Errorf("money not conserved: %d of 5000000, %d unallocated", total, got.Unallocated)
			}
		})
	}

	negative := domain.Money(-1)
	svc := application.NewRecommendationService(testkit.NewCategories(), bills, testkit.Clock{Time: now})
	if _, err := svc.Recommend(context.Background(), user, domain.RecommendationInput{ExpectedIncome: 1}, &negative); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("negative bills: got %v, want invalid input", err)
	}
}

// Income = bills + debt + buffer + savings + allocations + unallocated, also
// when the obligations exceed it and unallocated is the negative shortfall.
func TestRecommendationPartsAddUpToTheIncome(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7)) //nolint:gosec // a fixed seed makes a failure reproducible
	svc := application.NewRecommendationService(nil, nil, nil)
	amount := func(n int) domain.Money { return domain.Money(rng.IntN(n)) }
	enough, short := 0, 0
	for range 20_000 {
		in := domain.RecommendationInput{
			ExpectedIncome: 1 + amount(20_000_000), FixedBills: amount(6_000_000), DebtPayments: amount(3_000_000), MinimumBuffer: amount(2_000_000), RequestedSavings: amount(5_000_000),
			Mode:            []domain.RecommendationMode{domain.RecommendationConservative, domain.RecommendationBalanced, domain.RecommendationFlexible}[rng.IntN(3)],
			CategoryWeights: map[string]int{"a": rng.IntN(50), "b": rng.IntN(50), "c": rng.IntN(50)},
		}
		if rng.IntN(2) == 0 {
			in.LockedAllocations = map[string]domain.Money{"a": amount(1_000_000)}
		}
		r, err := svc.Generate(in)
		if errors.Is(err, domain.ErrBudgetOverallocated) {
			continue // more locked than there is to share out
		}
		if err != nil {
			t.Fatal(err)
		}
		sum := r.FixedBills + in.DebtPayments + r.MinimumBuffer + r.SavingsCommitment + r.Unallocated
		for _, v := range r.Allocations {
			if v < 0 {
				t.Fatalf("negative allocation: %+v", r)
			}
			sum += v
		}
		if sum != in.ExpectedIncome {
			t.Fatalf("the parts add up to %d of %d: %+v from %+v", sum, in.ExpectedIncome, r, in)
		}
		if len(r.Warnings) > 0 {
			short++
		} else {
			enough++
		}
	}
	if enough < 1000 || short < 1000 {
		t.Fatalf("too few cases to prove anything: %d enough, %d short", enough, short)
	}
}

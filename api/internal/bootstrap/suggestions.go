package bootstrap

import (
	"log/slog"

	"github.com/sakuplan/api/internal/adapters/ai"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/config"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

func newSuggestionService(cfg config.Config, logger *slog.Logger, repo domain.SuggestionRepository, users domain.UserRepository, budgets domain.BudgetRepository, bills domain.BillRepository, categories domain.CategoryRepository, transactions domain.TransactionRepository, allocations *application.BudgetService, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *application.SuggestionService {
	var explainer ports.SuggestionExplainer // stays nil without a key: templates only
	if cfg.AIAPIKey != "" {
		explainer = ai.NewExplainer(ai.Config{BaseURL: cfg.AIBaseURL, APIKey: cfg.AIAPIKey, Model: cfg.AIModel}, logger)
	}
	return application.NewSuggestionService(repo, users, budgets, bills, categories, transactions, allocations, explainer, application.DefaultExplanationLimits(), uow, clock, ids)
}

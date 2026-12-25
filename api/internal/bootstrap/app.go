package bootstrap

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sakuplan/api/internal/adapters/httpapi"
	"github.com/sakuplan/api/internal/adapters/postgres"
	"github.com/sakuplan/api/internal/adapters/ratelimit"
	"github.com/sakuplan/api/internal/adapters/security"
	"github.com/sakuplan/api/internal/adapters/system"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/config"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
	"go.uber.org/fx"
)

// coreProviders wires everything shared by every entry point (the HTTP
// server and the seed CLI): config, database, repositories, and
// application services. Entry-point-specific wiring (the HTTP server
// itself, or a seed invocation) is added on top by New() / NewSeed().
func coreProviders() fx.Option {
	return fx.Provide(
		config.Load,
		newLogger,
		newPool,
		postgres.NewStore,
		fx.Annotate(postgres.NewHealthChecker, fx.As(new(ports.HealthChecker))),
		fx.Annotate(system.NewClock, fx.As(new(ports.Clock))),
		fx.Annotate(system.NewIDGenerator, fx.As(new(ports.IDGenerator))),
		newPasswordHasher,
		newJWTManager,
		fx.Annotate(security.NewRefreshManager, fx.As(new(ports.RefreshTokenManager))),
		newGoogle,
		newUnitOfWork,
		fx.Annotate(postgres.NewUserRepo, fx.As(new(domain.UserRepository))),
		fx.Annotate(postgres.NewSessionRepo, fx.As(new(domain.SessionRepository))),
		fx.Annotate(postgres.NewAccountRepo, fx.As(new(domain.AccountRepository))),
		fx.Annotate(postgres.NewCategoryRepo, fx.As(new(domain.CategoryRepository))),
		fx.Annotate(postgres.NewTransactionRepo, fx.As(new(domain.TransactionRepository))),
		fx.Annotate(postgres.NewBudgetRepo, fx.As(new(domain.BudgetRepository))),
		fx.Annotate(postgres.NewBillRepo, fx.As(new(domain.BillRepository))),
		fx.Annotate(postgres.NewGoalRepo, fx.As(new(domain.GoalRepository))),
		fx.Annotate(postgres.NewAuditRepo, fx.As(new(domain.AuditRepository))),
		fx.Annotate(postgres.NewJobRepo, fx.As(new(domain.JobRepository))),
		fx.Annotate(postgres.NewUserDataRepo, fx.As(new(domain.UserDataRepository))),
		fx.Annotate(postgres.NewNotificationRepo, fx.As(new(domain.NotificationRepository))),
		fx.Annotate(postgres.NewSuggestionRepo, fx.As(new(domain.SuggestionRepository))),
		newAuthService,
		application.NewGoogleAuthService,
		newAccountDeletionService,
		application.NewUserService,
		application.NewAccountService,
		application.NewCategoryService,
		application.NewTransactionService,
		application.NewBudgetService,
		application.NewBillService,
		application.NewGoalService,
		application.NewPlanningService,
		application.NewBufferService,
		application.NewRecommendationService,
		application.NewReportingService,
		application.NewNotificationService,
		newSuggestionService,
		application.NewOnboardingService,
		application.NewNextBudgetService,
	)
}

func New() *fx.App { return fx.New(httpServer()) }

func httpServer() fx.Option {
	return fx.Options(
		coreProviders(),
		fx.Provide(newHTTPServices, newProxyConfig, httpapi.NewServer),
		fx.Invoke(runHTTPServer),
	)
}

func newLogger(cfg config.Config) *slog.Logger {
	level := slog.LevelInfo
	if cfg.Environment == "development" {
		return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}

func newPool(lc fx.Lifecycle, cfg config.Config) (*pgxpool.Pool, error) {
	pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { pool.Close(); return nil }})
	return pool, nil
}

func newPasswordHasher() ports.PasswordHasher {
	return security.NewArgon2Hasher(security.DefaultArgon2Config())
}

func newUnitOfWork(store *postgres.Store) ports.UnitOfWork { return store }

func newJWTManager(cfg config.Config) (ports.AccessTokenManager, error) {
	return security.NewJWTManager(security.JWTConfig{Secret: cfg.JWTSecret, Issuer: cfg.JWTIssuer, Audience: cfg.JWTAudience, TTL: cfg.AccessTTL})
}

func newGoogle(cfg config.Config) ports.GoogleIdentityProvider {
	return security.NewGoogle(security.GoogleConfig{ClientID: cfg.GoogleClientID, Secret: cfg.JWTSecret})
}

// newPasswordLimiter allows five password attempts per key in 15 minutes. Each
// service gets its own, so their keys cannot collide.
func newPasswordLimiter() ports.AttemptLimiter { return ratelimit.NewMemory(5, 15*time.Minute) }

func newAuthService(users domain.UserRepository, sessions domain.SessionRepository, audits domain.AuditRepository, hasher ports.PasswordHasher, access ports.AccessTokenManager, refresh ports.RefreshTokenManager, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator, cfg config.Config) (*application.AuthService, error) {
	// Mobile networks put many users behind one address, so its limit is wide.
	addresses := ratelimit.NewMemory(100, 15*time.Minute)
	return application.NewAuthService(users, sessions, audits, hasher, access, refresh, newPasswordLimiter(), addresses, uow, clock, ids, cfg.RefreshTTL)
}

func newAccountDeletionService(users domain.UserRepository, sessions domain.SessionRepository, data domain.UserDataRepository, jobs domain.JobRepository, audits domain.AuditRepository, hasher ports.PasswordHasher, google ports.GoogleIdentityProvider, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator, cfg config.Config) *application.AccountDeletionService {
	return application.NewAccountDeletionService(users, sessions, data, jobs, audits, hasher, google, newPasswordLimiter(), uow, clock, ids, cfg.DeletionGrace)
}

func newHTTPServices(auth *application.AuthService, google *application.GoogleAuthService, profiles *application.UserService, accounts *application.AccountService, categories *application.CategoryService, transactions *application.TransactionService, budgets *application.BudgetService, bills *application.BillService, goals *application.GoalService, planning *application.PlanningService, buffer *application.BufferService, recommendations *application.RecommendationService, reporting *application.ReportingService, deletion *application.AccountDeletionService, notifications *application.NotificationService, suggestions *application.SuggestionService, onboarding *application.OnboardingService, nextBudget *application.NextBudgetService) httpapi.Services {
	return httpapi.Services{Auth: auth, Google: google, Profiles: profiles, Accounts: accounts, Categories: categories, Transactions: transactions, Budgets: budgets, Bills: bills, Goals: goals, Planning: planning, Buffer: buffer, Recommendations: recommendations, Reporting: reporting, Deletion: deletion, Notifications: notifications, Suggestions: suggestions, Onboarding: onboarding, NextBudget: nextBudget}
}

func newProxyConfig(cfg config.Config) httpapi.ProxyConfig {
	return httpapi.ProxyConfig{Trusted: cfg.TrustedProxies, Header: cfg.ProxyHeader}
}

func runHTTPServer(lc fx.Lifecycle, server *httpapi.Server, cfg config.Config, logger *slog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				if err := server.App().Listen(cfg.HTTPAddress, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
					logger.Error("http_server_stopped", "error", err)
				}
			}()
			logger.Info("http_server_started", "address", cfg.HTTPAddress)
			return nil
		},
		OnStop: func(context.Context) error {
			return server.App().ShutdownWithTimeout(cfg.ShutdownTimeout)
		},
	})
}

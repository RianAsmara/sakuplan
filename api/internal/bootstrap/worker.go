package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
	"go.uber.org/fx"
)

// NewWorker builds the background-job process. Its stop timeout covers a full
// job lease, so a running job can always finish.
func NewWorker() *fx.App { return fx.New(worker()) }

func worker() fx.Option {
	return fx.Options(
		coreProviders(),
		fx.Provide(newJobRunner),
		fx.StopTimeout(application.JobLease+15*time.Second),
		fx.Invoke(runWorker),
	)
}

// newJobRunner registers every job kind and the periodic ones.
func newJobRunner(jobs domain.JobRepository, clock ports.Clock, ids ports.IDGenerator, logger *slog.Logger, deletion *application.AccountDeletionService, notifications *application.NotificationService) *application.JobRunner {
	handlers := map[string]application.JobHandler{
		domain.JobAccountDeletion: deletion.HandleJob,
		domain.JobNotificationScan: func(ctx context.Context, _ domain.Job) error {
			return notifications.ScanAll(ctx, clock.Now())
		},
	}
	// Every scan covers all current reminders and creates each one only once, so
	// a scan that fails is made up for by the next.
	periodic := []application.PeriodicJob{{Kind: domain.JobNotificationScan, Every: time.Hour, MaxAttempts: 3}}
	return application.NewJobRunner(jobs, clock, ids, logger, handlers, periodic)
}

func runWorker(lc fx.Lifecycle, runner *application.JobRunner, logger *slog.Logger) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				runner.Run(ctx)
			}()
			logger.Info("worker_started")
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			cancel()
			select {
			case <-done:
				logger.Info("worker_stopped")
				return nil
			case <-stopCtx.Done():
				return stopCtx.Err()
			}
		},
	})
}

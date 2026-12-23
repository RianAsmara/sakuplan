package application

import (
	"context"
	"errors"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

type idempotencyKey struct{ userID, operation, key, hash string }

// idempotent runs a monetary mutation in one unit of work, at most once per
// key. A key used before replays the original result, or fails when the request
// differs.
//
// Two requests with the same key can both find it unused. The unique key in the
// database then lets only one of them commit; the other gets ErrConflict and
// replays here, so a client that retried early does not see a failure and pay
// again under a new key.
func idempotent[T any](ctx context.Context, txs domain.TransactionRepository, uow ports.UnitOfWork, k idempotencyKey, replay func(domain.Transaction) (T, error), run func(txctx context.Context, out *T) error) (T, error) {
	var none T
	original := func() (T, error) {
		tx, err := txs.GetByIdempotency(ctx, k.userID, k.operation, k.key)
		if err != nil {
			return none, err
		}
		if tx.RequestHash != k.hash {
			return none, domain.ErrIdempotencyConflict
		}
		return replay(tx)
	}
	if out, err := original(); !errors.Is(err, domain.ErrNotFound) {
		return out, err
	}
	var out T
	runErr := uow.WithinTransaction(ctx, func(txctx context.Context) error { return run(txctx, &out) })
	if errors.Is(runErr, domain.ErrConflict) {
		if winner, err := original(); !errors.Is(err, domain.ErrNotFound) {
			return winner, err
		}
	}
	if runErr != nil {
		return none, runErr
	}
	return out, nil
}

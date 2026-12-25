package application

import (
	"context"

	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

// BufferService lets the user spend the buffer until the next payday (STS-002).
type BufferService struct {
	users  domain.UserRepository
	audits domain.AuditRepository
	cycles payCycles
	uow    ports.UnitOfWork
	clock  ports.Clock
	ids    ports.IDGenerator
}

func NewBufferService(users domain.UserRepository, audits domain.AuditRepository, txs domain.TransactionRepository, budgets domain.BudgetRepository, uow ports.UnitOfWork, clock ports.Clock, ids ports.IDGenerator) *BufferService {
	return &BufferService{users: users, audits: audits, cycles: payCycles{txs, budgets}, uow: uow, clock: clock, ids: ids}
}

// SetReleased releases or restores the buffer and returns the user as stored.
// Asking for the state it already has changes nothing.
func (s *BufferService) SetReleased(ctx context.Context, userID string, released bool) (domain.User, error) {
	var user domain.User
	err := s.uow.WithinTransaction(ctx, func(txctx context.Context) error {
		var err error
		if user, err = s.users.GetByID(txctx, userID); err != nil {
			return err
		}
		now, err := inUserTimezone(user, s.clock.Now())
		if err != nil {
			return err
		}
		cycle, err := s.cycles.at(txctx, user, now)
		if err != nil {
			return err
		}
		since, action, changed := cycle.start, "buffer.restored", false
		if released {
			action = "buffer.released"
			changed, err = s.users.ReleaseBuffer(txctx, userID, domain.CalendarDate(now), since, now)
		} else {
			changed, err = s.users.RestoreBuffer(txctx, userID, since, now)
		}
		if err != nil {
			return err
		}
		if changed {
			if err = s.audits.Append(txctx, domain.AuditEvent{ID: s.ids.New(), ActorType: "user", ActorID: userID, Action: action, TargetType: "user", TargetID: userID, OccurredAt: now}); err != nil {
				return err
			}
		}
		// Also without a change: a release of an earlier cycle may be gone.
		user, err = s.users.GetByID(txctx, userID)
		return err
	})
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

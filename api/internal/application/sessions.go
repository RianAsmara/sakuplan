package application

import (
	"context"
	"slices"

	"github.com/sakuplan/api/internal/domain"
)

// ListSessions returns the user's active sessions, the current one first and
// the rest by most recent activity.
func (s *AuthService) ListSessions(ctx context.Context, userID, currentID string) ([]domain.Session, error) {
	sessions, err := s.sessions.ListActive(ctx, userID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(sessions, func(v domain.Session) bool { return v.ID == currentID }); i >= 0 {
		current := sessions[i]
		current.Current = true
		sessions = slices.Insert(slices.Delete(sessions, i, i+1), 0, current)
	}
	return sessions, nil
}

func (s *AuthService) RevokeSession(ctx context.Context, userID, sessionID string) error {
	return s.sessions.RevokeFamilyForUser(ctx, userID, sessionID, s.clock.Now())
}

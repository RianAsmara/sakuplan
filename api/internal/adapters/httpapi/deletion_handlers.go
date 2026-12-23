package httpapi

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/sakuplan/api/internal/domain"
)

type accountDeletionRequest struct {
	Confirmation string `json:"confirmation"`
}

type accountDeletionResponse struct {
	Status       domain.UserStatus `json:"status"`
	ScheduledFor time.Time         `json:"scheduled_for"`
}

func (s *Server) requestAccountDeletion(c fiber.Ctx) error {
	var req accountDeletionRequest
	if err := c.Bind().Body(&req); err != nil {
		return domain.ErrInvalidInput
	}
	scheduledFor, err := s.svc.Deletion.Request(c, userID(c), req.Confirmation)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusAccepted).JSON(accountDeletionResponse{Status: domain.UserStatusDeletionPending, ScheduledFor: scheduledFor})
}

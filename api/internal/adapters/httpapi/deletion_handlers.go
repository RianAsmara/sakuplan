package httpapi

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

type accountDeletionRequest struct {
	Confirmation  string `json:"confirmation"`
	Password      string `json:"password"`
	GoogleIDToken string `json:"google_id_token"`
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
	scheduledFor, err := s.svc.Deletion.Request(c, userID(c), application.RequestDeletionInput{Confirmation: req.Confirmation, Password: req.Password, GoogleIDToken: req.GoogleIDToken})
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusAccepted).JSON(accountDeletionResponse{Status: domain.UserStatusDeletionPending, ScheduledFor: scheduledFor})
}

func (s *Server) startOver(c fiber.Ctx) error {
	var req accountDeletionRequest
	if err := c.Bind().Body(&req); err != nil {
		return domain.ErrInvalidInput
	}
	user, err := s.svc.Deletion.StartOver(c, userID(c), application.RequestDeletionInput{Confirmation: req.Confirmation, Password: req.Password, GoogleIDToken: req.GoogleIDToken})
	if err != nil {
		return err
	}
	return c.JSON(mapUser(user))
}

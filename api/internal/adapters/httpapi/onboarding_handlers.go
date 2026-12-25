package httpapi

import (
	"github.com/gofiber/fiber/v3"

	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

func (s *Server) previewOnboarding(c fiber.Ctx) error {
	var req application.OnboardingAnswers
	if err := c.Bind().Body(&req); err != nil {
		return domain.ErrInvalidInput
	}
	preview, err := s.svc.Onboarding.Preview(c, userID(c), req)
	if err != nil {
		return err
	}
	return c.JSON(preview)
}

func (s *Server) applyOnboarding(c fiber.Ctx) error {
	var req application.ApplyOnboardingInput
	if err := c.Bind().Body(&req); err != nil {
		return domain.ErrInvalidInput
	}
	req.IdempotencyKey = c.Get("Idempotency-Key")
	user, err := s.svc.Onboarding.Apply(c, userID(c), req)
	if err != nil {
		return err
	}
	return c.JSON(mapUser(user))
}

func (s *Server) skipOnboarding(c fiber.Ctx) error {
	user, err := s.svc.Onboarding.Skip(c, userID(c))
	if err != nil {
		return err
	}
	return c.JSON(mapUser(user))
}

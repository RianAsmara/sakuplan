package httpapi

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

type sessionResponse struct {
	ID           string    `json:"id"`
	UserAgent    string    `json:"user_agent"`
	LastActiveAt time.Time `json:"last_active_at"`
	CreatedAt    time.Time `json:"created_at"`
	Current      bool      `json:"current"`
}

func (s *Server) listSessions(c fiber.Ctx) error {
	currentID, _ := c.Locals(localSessionID).(string)
	items, err := s.svc.Auth.ListSessions(c, userID(c), currentID)
	if err != nil {
		return err
	}
	out := make([]sessionResponse, 0, len(items))
	for _, v := range items {
		out = append(out, sessionResponse{ID: v.ID, UserAgent: v.UserAgent, LastActiveAt: v.LastActiveAt, CreatedAt: v.CreatedAt, Current: v.Current})
	}
	return c.JSON(fiber.Map{"data": out})
}

func (s *Server) revokeSession(c fiber.Ctx) error {
	if err := s.svc.Auth.RevokeSession(c, userID(c), c.Params("id")); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

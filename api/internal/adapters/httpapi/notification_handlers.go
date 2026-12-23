package httpapi

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/sakuplan/api/internal/domain"
)

type notificationResponse struct {
	ID        string                  `json:"id"`
	Type      domain.NotificationType `json:"type"`
	Message   string                  `json:"message"`
	ReadAt    *time.Time              `json:"read_at"`
	CreatedAt time.Time               `json:"created_at"`
}

func mapNotification(v domain.Notification) notificationResponse {
	return notificationResponse{ID: v.ID, Type: v.Type, Message: v.Message, ReadAt: v.ReadAt, CreatedAt: v.CreatedAt}
}

type notificationListMeta struct {
	NextCursor  string `json:"next_cursor,omitempty"`
	UnreadCount int64  `json:"unread_count"`
}

func (s *Server) listNotifications(c fiber.Ctx) error {
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil {
		return domain.ErrInvalidInput
	}
	inbox, err := s.svc.Notifications.List(c, userID(c), domain.Page{Limit: limit, Cursor: c.Query("cursor")})
	if err != nil {
		return err
	}
	out := make([]notificationResponse, 0, len(inbox.Items))
	for _, item := range inbox.Items {
		out = append(out, mapNotification(item))
	}
	return c.JSON(fiber.Map{"data": out, "meta": notificationListMeta{NextCursor: inbox.NextCursor, UnreadCount: inbox.UnreadCount}})
}

func (s *Server) markNotificationRead(c fiber.Ctx) error {
	v, err := s.svc.Notifications.MarkRead(c, userID(c), c.Params("id"))
	if err != nil {
		return err
	}
	return c.JSON(mapNotification(v))
}

// notificationPreferencesBody uses pointers so a missing field is rejected
// instead of silently turning that type off.
type notificationPreferencesBody struct {
	BillReminder   *bool `json:"bill_reminder"`
	Budget80       *bool `json:"budget_80"`
	BudgetExceeded *bool `json:"budget_exceeded"`
	DailySpending  *bool `json:"daily_spending"`
	GoalBehind     *bool `json:"goal_behind"`
	WeeklySummary  *bool `json:"weekly_summary"`
}

func mapNotificationPreferences(p domain.NotificationPreferences) notificationPreferencesBody {
	return notificationPreferencesBody{BillReminder: &p.BillReminder, Budget80: &p.Budget80, BudgetExceeded: &p.BudgetExceeded, DailySpending: &p.DailySpending, GoalBehind: &p.GoalBehind, WeeklySummary: &p.WeeklySummary}
}

func (s *Server) getNotificationPreferences(c fiber.Ctx) error {
	prefs, err := s.svc.Notifications.Preferences(c, userID(c))
	if err != nil {
		return err
	}
	return c.JSON(mapNotificationPreferences(prefs))
}

func (s *Server) updateNotificationPreferences(c fiber.Ctx) error {
	var req notificationPreferencesBody
	if err := c.Bind().Body(&req); err != nil {
		return domain.ErrInvalidInput
	}
	if req.BillReminder == nil || req.Budget80 == nil || req.BudgetExceeded == nil || req.DailySpending == nil || req.GoalBehind == nil || req.WeeklySummary == nil {
		return domain.ErrInvalidInput
	}
	prefs, err := s.svc.Notifications.UpdatePreferences(c, userID(c), domain.NotificationPreferences{
		BillReminder: *req.BillReminder, Budget80: *req.Budget80, BudgetExceeded: *req.BudgetExceeded,
		DailySpending: *req.DailySpending, GoalBehind: *req.GoalBehind, WeeklySummary: *req.WeeklySummary,
	})
	if err != nil {
		return err
	}
	return c.JSON(mapNotificationPreferences(prefs))
}

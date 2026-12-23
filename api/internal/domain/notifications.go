package domain

import (
	"context"
	"time"
)

type NotificationType string

const (
	NotificationBillReminder   NotificationType = "bill_reminder"
	NotificationBudget80       NotificationType = "budget_80"
	NotificationBudgetExceeded NotificationType = "budget_exceeded"
	NotificationDailySpending  NotificationType = "daily_spending"
	NotificationGoalBehind     NotificationType = "goal_behind"
	NotificationWeeklySummary  NotificationType = "weekly_summary"
)

// Notification is one in-app inbox item. DedupeKey identifies the occurrence
// it reports and is unique per user, so rescanning never repeats it.
type Notification struct {
	ID        string
	UserID    string
	Type      NotificationType
	Message   string
	DedupeKey string
	ReadAt    *time.Time
	CreatedAt time.Time
}

type NotificationPreferences struct {
	BillReminder   bool
	Budget80       bool
	BudgetExceeded bool
	DailySpending  bool
	GoalBehind     bool
	WeeklySummary  bool
}

// DefaultNotificationPreferences applies until the user changes something.
func DefaultNotificationPreferences() NotificationPreferences {
	return NotificationPreferences{BillReminder: true, Budget80: true, BudgetExceeded: true, DailySpending: true, GoalBehind: true, WeeklySummary: true}
}

// DaySpending is expense activity excluding recurring-bill payments. Liquid is
// the part of Total paid from accounts that count towards the liquid balance.
type DaySpending struct {
	Total  Money
	Liquid Money
}

type NotificationRepository interface {
	// Preferences returns ErrNotFound when the user never changed them.
	Preferences(ctx context.Context, userID string) (NotificationPreferences, error)
	SavePreferences(ctx context.Context, userID string, p NotificationPreferences, at time.Time) error
	// Add stores n unless its dedupe key already exists for the user.
	Add(ctx context.Context, n Notification) error
	List(ctx context.Context, userID string, page Page) ([]Notification, string, error)
	UnreadCount(ctx context.Context, userID string) (int64, error)
	// MarkRead keeps an existing read time.
	MarkRead(ctx context.Context, userID, id string, at time.Time) (Notification, error)
	SpendingExcludingBills(ctx context.Context, userID string, start, end time.Time) (DaySpending, error)
	// ActiveUserIDs lists active users in id order, starting after afterID.
	ActiveUserIDs(ctx context.Context, afterID string, limit int) ([]string, error)
}

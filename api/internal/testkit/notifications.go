package testkit

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

// Notifications derives spending and active users from the other fakes, the
// way the SQL reads their tables. Any of them may be nil.
type Notifications struct {
	mu           sync.Mutex
	Items        []domain.Notification
	Prefs        map[string]domain.NotificationPreferences
	Users        *Users
	Transactions *Transactions
	Accounts     *Accounts
	Bills        *Bills
}

func NewNotifications() *Notifications {
	return &Notifications{Prefs: map[string]domain.NotificationPreferences{}}
}
func (r *Notifications) Preferences(_ context.Context, u string) (domain.NotificationPreferences, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.Prefs[u]
	if !ok {
		return domain.NotificationPreferences{}, domain.ErrNotFound
	}
	return p, nil
}
func (r *Notifications) SavePreferences(_ context.Context, u string, p domain.NotificationPreferences, _ time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Prefs[strings.Clone(u)] = p
	return nil
}
func (r *Notifications) Add(_ context.Context, n domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.Items {
		if v.UserID == n.UserID && v.DedupeKey == n.DedupeKey {
			return nil
		}
	}
	r.Items = append(r.Items, n)
	return nil
}
func newerFirst(a, b domain.Notification) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	return a.ID > b.ID
}
func (r *Notifications) List(_ context.Context, u string, p domain.Page) ([]domain.Notification, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p = p.Normalized()
	var cursor *domain.Notification
	mine := []domain.Notification{}
	for _, n := range r.Items {
		if n.UserID != u {
			continue
		}
		mine = append(mine, n)
		if n.ID == p.Cursor {
			cursor = &n
		}
	}
	out := []domain.Notification{}
	for _, n := range mine {
		if p.Cursor == "" || (cursor != nil && newerFirst(*cursor, n)) {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return newerFirst(out[i], out[j]) })
	if len(out) > p.Limit {
		out = out[:p.Limit]
		return out, out[p.Limit-1].ID, nil
	}
	return out, "", nil
}
func (r *Notifications) UnreadCount(_ context.Context, u string) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var count int64
	for _, n := range r.Items {
		if n.UserID == u && n.ReadAt == nil {
			count++
		}
	}
	return count, nil
}
func (r *Notifications) MarkRead(_ context.Context, u, id string, at time.Time) (domain.Notification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, n := range r.Items {
		if n.UserID != u || n.ID != id {
			continue
		}
		if n.ReadAt == nil {
			n.ReadAt = &at
			r.Items[i] = n
		}
		return n, nil
	}
	return domain.Notification{}, domain.ErrNotFound
}
func (r *Notifications) SpendingExcludingBills(_ context.Context, u string, start, end time.Time) (domain.DaySpending, error) {
	var d domain.DaySpending
	if r.Transactions == nil {
		return d, nil
	}
	paidBills := map[string]bool{}
	if r.Bills != nil {
		for _, o := range r.Bills.Occurrences {
			paidBills[o.TransactionID] = true
		}
	}
	for _, t := range r.Transactions.ByID {
		if t.UserID != u || t.Type != domain.TransactionExpense || t.ReversedByID != "" || t.OccurredAt.Before(start) || !t.OccurredAt.Before(end) || paidBills[t.ID] {
			continue
		}
		d.Total += t.Amount
		for _, e := range t.Entries {
			a := r.Accounts.ByID[e.AccountID]
			if e.Direction == domain.EntryDebit && a.Spendable && a.ArchivedAt == nil {
				d.Liquid += e.Amount
			}
		}
	}
	return d, nil
}
func (r *Notifications) ActiveUserIDs(_ context.Context, after string, limit int) ([]string, error) {
	r.Users.mu.Lock()
	defer r.Users.mu.Unlock()
	ids := []string{}
	for id, u := range r.Users.ByID {
		if u.Status == domain.UserStatusActive && id > after {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) > limit {
		ids = ids[:limit]
	}
	return ids, nil
}

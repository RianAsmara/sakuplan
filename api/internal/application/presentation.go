package application

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/sakuplan/api/internal/domain"
)

var indonesianMonths = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// formatRupiah renders whole rupiah with dot separators, e.g. Rp1.250.000.
func formatRupiah(amount domain.Money) string {
	digits := strconv.FormatInt(amount.Int64(), 10)
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	var out strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte('.')
		}
		out.WriteRune(digit)
	}
	return sign + "Rp" + out.String()
}

func formatIndonesianDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), indonesianMonths[t.Month()-1], t.Year())
}

// inUserTimezone moves at to the user's timezone, which decides date boundaries.
func inUserTimezone(user domain.User, at time.Time) (time.Time, error) {
	if user.Timezone == "" {
		return at, nil
	}
	location, err := time.LoadLocation(user.Timezone)
	if err != nil {
		return time.Time{}, domain.ErrInvalidInput
	}
	return at.In(location), nil
}

// calendarDateIn is the date an instant falls on in location.
func calendarDateIn(at time.Time, location *time.Location) time.Time {
	if at.IsZero() {
		return at
	}
	return domain.CalendarDate(at.In(location))
}

// startOfDateIn is the instant a calendar date begins in location. Where clocks
// skip midnight, time.Date can land on the evening before; the date then begins
// an hour later.
func startOfDateIn(date time.Time, location *time.Location) time.Time {
	y, m, d := date.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, location)
	if start.Day() != date.Day() {
		start = start.Add(time.Hour)
	}
	return start
}

// datesIn is the half-open range of instants covering the calendar dates first
// to last, both included, in location.
func datesIn(first, last time.Time, location *time.Location) (start, end time.Time) {
	return startOfDateIn(first, location), startOfDateIn(domain.CalendarDate(last).AddDate(0, 0, 1), location)
}

// monthDates is the first and last calendar date of the month at falls in.
func monthDates(at time.Time) (first, last time.Time) {
	y, m, _ := at.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC), time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC)
}

// daysBetween counts calendar days from one date to a later one. Hours would be
// wrong across a clock change.
func daysBetween(from, to time.Time) int {
	return int(domain.CalendarDate(to).Sub(domain.CalendarDate(from)) / (24 * time.Hour))
}

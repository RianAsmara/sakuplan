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

// calendarDate drops time and zone, matching how date columns are read back.
// Two calendar dates compare as dates, whatever zone they came from.
func calendarDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// startOfDateIn is the instant a date-column value begins in location.
func startOfDateIn(date time.Time, location *time.Location) time.Time {
	y, m, d := date.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, location)
}

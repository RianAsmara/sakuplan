package application

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/sakuplan/api/internal/domain"
)

var (
	// A run of digits with separators, and the unit after it if there is one.
	writtenAmount = regexp.MustCompile(`([0-9][0-9.,]*)(?:[ -]*(ribu|rb|juta|jt|miliar|milyar)\b)?`)
	plainNumber   = regexp.MustCompile(`^[0-9]{1,12}$`)
	groupedNumber = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{3}){1,3}$`)
	decimalNumber = regexp.MustCompile(`^([0-9]{1,6})[.,]([0-9]{1,3})$`)

	unitValues = map[string]domain.Money{"ribu": 1_000, "rb": 1_000, "juta": 1_000_000, "jt": 1_000_000, "miliar": 1_000_000_000, "milyar": 1_000_000_000}

	// Whole words, because they also occur inside harmless ones: "empat" in
	// "tempat", "laba" in "belaban".
	forbiddenWords = []string{
		"nol", "satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "kedua", "ketiga", "keempat",
		"rb", "jt", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten",
		"laba", "labanya", "emas", "bunga", "gain", "gains", "modal", "aset",
	}
	// Parts of words. They may reject a harmless text; the template replaces it.
	forbiddenParts = []string{
		"puluh", "belas", "ratus", "ribu", "juta", "miliar", "milyar", "triliun", "persen", "perempat", "pertiga", "paruh", "setengah", "lipat", "ganda",
		"hundred", "thousand", "million", "billion", "percent", "half", "double",
		"untung", "profit", "invest", "cuan", "imbal", "return", "saham", "reksa", "deposito", "obligasi", "dividen", "kripto", "crypto", "trading", "yield", "interest",
	}
)

// explanationIsGrounded reports whether AI text is safe to show with a
// suggestion (AI-003): every amount in it is one of the suggestion's own, and it
// names no percentage, return, profit or investment. It rejects what it cannot
// read, such as amounts in words.
func explanationIsGrounded(text string, v domain.BudgetSuggestion) bool {
	text = strings.ToLower(text)
	for _, r := range text {
		// Look-alikes: other scripts, accents put on letters, digits like ½ or ٣.
		foreign := unicode.IsLetter(r) && r > unicode.MaxLatin1 || unicode.IsMark(r) || unicode.IsNumber(r) && r > unicode.MaxASCII
		if foreign || r == '%' || r == '‰' || unicode.Is(unicode.Sc, r) {
			return false
		}
	}
	facts := []domain.Money{v.AverageAmount, v.CurrentAmount, v.SuggestedAmount}
	for _, match := range writtenAmount.FindAllStringSubmatch(text, -1) {
		amount, ok := parseAmount(strings.TrimRight(match[1], ".,"), unitValues[match[2]])
		if !ok || !slices.Contains(facts, amount) {
			return false
		}
	}
	rest := writtenAmount.ReplaceAllString(text, " ")
	if slices.ContainsFunc(forbiddenParts, func(part string) bool { return strings.Contains(rest, part) }) {
		return false
	}
	words := strings.FieldsFunc(rest, func(r rune) bool { return !unicode.IsLetter(r) })
	return !slices.ContainsFunc(words, func(word string) bool { return slices.Contains(forbiddenWords, word) })
}

// parseAmount reads "1500000", "1.500.000" and, with a unit, "1,5" or "1.5".
// A unit of zero means none was written.
func parseAmount(digits string, unit domain.Money) (domain.Money, bool) {
	scale := max(unit, 1)
	if plainNumber.MatchString(digits) || groupedNumber.MatchString(digits) {
		value, err := strconv.ParseInt(strings.ReplaceAll(digits, ".", ""), 10, 64)
		if err != nil || value > 1_000_000_000_000/scale.Int64() {
			return 0, false
		}
		return domain.Money(value) * scale, true
	}
	parts := decimalNumber.FindStringSubmatch(digits)
	if parts == nil || unit == 0 {
		return 0, false
	}
	whole, wholeErr := strconv.ParseInt(parts[1], 10, 64)
	fraction, fractionErr := strconv.ParseInt((parts[2] + "00")[:3], 10, 64)
	if wholeErr != nil || fractionErr != nil {
		return 0, false
	}
	return domain.Money(whole)*unit + domain.Money(fraction)*(unit/1000), true
}

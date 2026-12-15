package localization

import (
	"regexp"
	"strings"

	"golang.org/x/text/language"
)

// Number preserves the input's exact decimal digits and visible scale.
// The zero value is invalid; use ParseNumber.
type Number struct {
	raw string
}

var decimalSyntax = regexp.MustCompile("^-?(0|[1-9][0-9]{0,59})(\\.[0-9]{1,18})?$")

func ParseNumber(s string) (Number, error) {
	if len(s) > 80 || !decimalSyntax.MatchString(s) {
		return Number{}, ErrArgument
	}
	return Number{raw: s}, nil
}

func (n Number) String() string { return n.raw }

func (n Number) parts() (string, string) {
	i, f, _ := strings.Cut(strings.TrimPrefix(n.raw, "-"), ".")
	return i, f
}

// Category implements the CLDR cardinal rules for English and Arabic only.
// It uses exact decimal operands, not binary floating point or rounded counts.
func Category(t language.Tag, n Number) (string, error) {
	if n.raw == "" {
		return "", ErrArgument
	}
	i, f := n.parts()
	switch base(t) {
	case "en":
		if i == "1" && f == "" {
			return "one", nil
		}
	case "ar":
		if strings.Trim(f, "0") != "" {
			return "other", nil
		}
		switch i {
		case "0":
			return "zero", nil
		case "1":
			return "one", nil
		case "2":
			return "two", nil
		}
		mod := 0
		for _, digit := range i {
			mod = (mod*10 + int(digit-'0')) % 100
		}
		if mod >= 3 && mod <= 10 {
			return "few", nil
		}
		if mod >= 11 && mod <= 99 {
			return "many", nil
		}
	default:
		return "", ErrLocale
	}
	return "other", nil
}

func categories(t language.Tag) []string {
	if base(t) == "ar" {
		return []string{"zero", "one", "two", "few", "many", "other"}
	}
	return []string{"one", "other"}
}

// OrdinalCategory selects a CLDR ordinal form for an integer position.
// Decimal inputs are accepted only if the fractional digits are all zero.
// The caller chooses a message from this category independently of cardinal forms.
func OrdinalCategory(t language.Tag, n Number) (string, error) {
	if n.raw == "" {
		return "", ErrArgument
	}
	i, f := n.parts()
	if strings.Trim(f, "0") != "" {
		return "", ErrArgument
	}
	switch base(t) {
	case "ar":
		return "other", nil
	case "en":
		if len(i) > 1 && i[len(i)-2] == '1' {
			return "other", nil
		}
		switch i[len(i)-1] {
		case '1':
			return "one", nil
		case '2':
			return "two", nil
		case '3':
			return "few", nil
		}
		return "other", nil
	default:
		return "", ErrLocale
	}
}

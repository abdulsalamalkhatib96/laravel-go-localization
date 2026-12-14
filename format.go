package localization

import (
	"math/big"
	"strings"
	"time"

	"golang.org/x/text/currency"
	"golang.org/x/text/language"
)

// NumberOptions controls explicit presentation. Use nil Scale to retain the
// visible fraction; otherwise round half away from zero to the requested scale.
type NumberOptions struct {
	Scale *int
	Group bool
}

func round(n Number, scale int) (string, string, error) {
	if scale < 0 || scale > 18 || n.raw == "" {
		return "", "", ErrArgument
	}
	i, f := n.parts()
	if len(f) <= scale {
		return i, f + strings.Repeat("0", scale-len(f)), nil
	}
	digits := i + f[:scale]
	v, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return "", "", ErrArgument
	}
	if f[scale] >= '5' {
		v.Add(v, big.NewInt(1))
	}
	s := v.String()
	if len(s) <= scale {
		s = strings.Repeat("0", scale+1-len(s)) + s
	}
	return s[:len(s)-scale], s[len(s)-scale:], nil
}

func grouping(s string, sep string) string {
	var b strings.Builder
	for i, d := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(d)
	}
	return b.String()
}

func arabicDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '٠' + r - '0'
		}
		return r
	}, s)
}

// FormatNumber provides a deliberately restricted exact decimal formatter.
// English uses ASCII digits; Arabic uses Arabic-Indic digits and separators.
// Regional numbering-system overrides and full ICU formatting are not supported.
func FormatNumber(t language.Tag, n Number, opt NumberOptions) (string, error) {
	if !supportedLanguage(t) {
		return "", ErrLocale
	}
	if n.raw == "" {
		return "", ErrArgument
	}
	i, f := n.parts()
	if opt.Scale != nil {
		var err error
		i, f, err = round(n, *opt.Scale)
		if err != nil {
			return "", err
		}
	}
	decimal, group := ".", ","
	if IsRTL(t) {
		decimal, group = "٫", "٬"
	}
	negative := strings.HasPrefix(n.raw, "-") && strings.Trim(i+f, "0") != ""
	if opt.Group {
		i = grouping(i, group)
	}
	if f != "" {
		i += decimal + f
	}
	if negative {
		i = "-" + i
	}
	if IsRTL(t) {
		i = arabicDigits(i)
	}
	return i, nil
}

// FormatCurrency uses an explicit ISO 4217 code and explicit rounding scale.
// It intentionally renders the ISO code instead of potentially ambiguous symbols.
func FormatCurrency(t language.Tag, n Number, code string, opt NumberOptions) (string, error) {
	if opt.Scale == nil || len(code) != 3 || code != strings.ToUpper(code) {
		return "", ErrArgument
	}
	if _, err := currency.ParseISO(code); err != nil || code == "XXX" {
		return "", ErrArgument
	}
	s, err := FormatNumber(t, n, opt)
	if err != nil {
		return "", err
	}
	return s + "\u00a0" + code, nil
}

// FormatDate renders a numeric Gregorian date in the explicitly supplied
// time zone. It does not implement locale calendars or localized month names.
func FormatDate(t language.Tag, value time.Time, zone *time.Location) (string, error) {
	if zone == nil {
		return "", ErrArgument
	}
	if !supportedLanguage(t) {
		return "", ErrLocale
	}
	layout := "02/01/2006"
	region, _ := t.Region()
	if base(t) == "en" && region.String() == "US" {
		layout = "01/02/2006"
	}
	s := value.In(zone).Format(layout)
	if IsRTL(t) {
		s = arabicDigits(s)
	}
	return s, nil
}

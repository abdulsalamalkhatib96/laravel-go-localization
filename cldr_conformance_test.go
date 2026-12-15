package localization

import (
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

// Finite cardinal examples from Unicode CLDR release-49, supplemental/plurals.xml.
// Source and limitations are recorded in docs/verification.md.
func TestCLDR49CardinalSamples(t *testing.T) {
	type sample struct {
		locale language.Tag
		form   string
		values string
	}
	for _, s := range []sample{
		{language.English, "one", "1"},
		{language.English, "other", "0 2~16 100 1000 10000 100000 1000000 0.0~1.5 10.0 100.0 1000.0 10000.0 100000.0 1000000.0"},
		{language.Arabic, "zero", "0 0.0 0.00 0.000 0.0000"},
		{language.Arabic, "one", "1 1.0 1.00 1.000 1.0000"},
		{language.Arabic, "two", "2 2.0 2.00 2.000 2.0000"},
		{language.Arabic, "few", "3~10 103~110 1003 3.0 4.0 5.0 6.0 7.0 8.0 9.0 10.0 103.0 1003.0"},
		{language.Arabic, "many", "11~26 111 1011 11.0 12.0 13.0 14.0 15.0 16.0 17.0 18.0 111.0 1011.0"},
		{language.Arabic, "other", "100~102 200~202 300~302 400~402 500~502 600 1000 10000 100000 1000000 0.1~0.9 1.1~1.7 10.1 100.0 1000.0 10000.0 100000.0 1000000.0"},
	} {
		for _, v := range strings.Fields(s.values) {
			for _, n := range expandSample(t, v) {
				for _, value := range []string{n, "-" + n} {
					got, err := Category(s.locale, testNumber(t, value))
					if err != nil || got != s.form {
						t.Errorf("%s %s: got %q %v; want %s", s.locale, value, got, err, s.form)
					}
				}
			}
		}
	}
}

func expandSample(t *testing.T, s string) []string {
	t.Helper()
	a, b, ok := strings.Cut(s, "~")
	if !ok {
		return []string{a}
	}
	scale := 0
	if _, frac, ok := strings.Cut(a, "."); ok {
		scale = len(frac)
	}
	lo, err := strconv.Atoi(strings.ReplaceAll(a, ".", ""))
	if err != nil {
		t.Fatal(err)
	}
	hi, err := strconv.Atoi(strings.ReplaceAll(b, ".", ""))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i := lo; i <= hi; i++ {
		n := strconv.Itoa(i)
		if scale > 0 {
			if len(n) <= scale {
				n = strings.Repeat("0", scale+1-len(n)) + n
			}
			n = n[:len(n)-scale] + "." + n[len(n)-scale:]
		}
		out = append(out, n)
	}
	return out
}

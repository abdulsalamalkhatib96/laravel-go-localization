package localization

import (
	"golang.org/x/text/language"
	"testing"
)

func TestOrdinalPositions(t *testing.T) {
	for input, want := range map[string]string{"1": "one", "2": "two", "3": "few", "4": "other", "11": "other", "112": "other", "13": "other", "-21.00": "one", "1200000000000000000000000022": "two", "123": "few"} {
		n, e := ParseNumber(input)
		if e != nil {
			t.Fatal(e)
		}
		if v, e := OrdinalCategory(language.English, n); e != nil || v != want {
			t.Fatal(input, v, e)
		}
		if v, e := OrdinalCategory(language.Arabic, n); e != nil || v != "other" {
			t.Fatal(input, v, e)
		}
	}
	n, _ := ParseNumber("1.1")
	if _, e := OrdinalCategory(language.English, n); e != ErrArgument {
		t.Fatal(e)
	}
	if _, e := OrdinalCategory(language.Arabic, Number{}); e != ErrArgument {
		t.Fatal(e)
	}
}

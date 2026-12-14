package localization

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"io/fs"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/text/language"
)

func testConfig() Config {
	return Config{Default: "en", Supported: []string{"en", "ar"}}
}

func testCatalog(t testing.TB) *Catalog {
	t.Helper()
	c, err := Load(os.DirFS("testdata/lang"), testConfig())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func testNumber(t testing.TB, s string) Number {
	t.Helper()
	n, err := ParseNumber(s)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func data(en, ar string) fstest.MapFS {
	return fstest.MapFS{
		"en.json": &fstest.MapFile{Data: []byte(en)},
		"ar.json": &fstest.MapFile{Data: []byte(ar)},
	}
}

func TestCardinal(t *testing.T) {
	cases := []struct {
		tag  language.Tag
		n    string
		want string
	}{
		{language.English, "1", "one"},
		{language.English, "-1", "one"},
		{language.English, "1.0", "other"},
		{language.English, "0", "other"},
		{language.Arabic, "0", "zero"},
		{language.Arabic, "-0.00", "zero"},
		{language.Arabic, "1.0", "one"},
		{language.Arabic, "2", "two"},
		{language.Arabic, "3", "few"},
		{language.Arabic, "10.000", "few"},
		{language.Arabic, "11", "many"},
		{language.Arabic, "99", "many"},
		{language.Arabic, "100", "other"},
		{language.Arabic, "101", "other"},
		{language.Arabic, "103", "few"},
		{language.Arabic, "3.1", "other"},
		{language.Arabic, "11.25", "other"},
		{language.Arabic, "100000000000000000000000000000000000000011", "many"},
	}
	for _, tc := range cases {
		got, err := Category(tc.tag, testNumber(t, tc.n))
		if err != nil || got != tc.want {
			t.Errorf("%s %s: %q %v; want %q", tc.tag, tc.n, got, err, tc.want)
		}
	}
	for _, s := range []string{"", "NaN", "1e3", "01", "1.", "1.0000000000000000000", "+1"} {
		if _, err := ParseNumber(s); !errors.Is(err, ErrArgument) {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestTranslationAndFallback(t *testing.T) {
	c := testCatalog(t)
	for _, tc := range []struct {
		tag  language.Tag
		want string
	}{
		{language.English, "Hello, Ali"},
		{language.Arabic, "مرحباً، Ali"},
		{language.MustParse("ar-AE"), "مرحباً، Ali"},
		{language.French, "Hello, Ali"},
	} {
		got, err := c.T(tc.tag, "orders.greeting", Params{"name": "Ali"})
		if got != tc.want || err != nil {
			t.Fatalf("%q %v", got, err)
		}
	}
	c, err := Load(data(
		"{"+"\"items\":{\"one\":\"one\",\"other\":\"other\"}}",
		"{}",
	), testConfig())
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Plural(language.Arabic, "items", testNumber(t, "1.0"), nil)
	if got != "other" || err != nil {
		t.Fatalf("fallback must use English plural: %q %v", got, err)
	}
	if _, err := c.T(language.English, "items", nil); !errors.Is(err, ErrMessageKind) {
		t.Fatal(err)
	}
	if _, err := c.T(language.Arabic, "unknown", nil); !errors.Is(err, ErrMissingKey) {
		t.Fatal(err)
	}
	if len(c.Lint()) != 1 {
		t.Fatal(c.Lint())
	}
}

func TestInvalidCatalog(t *testing.T) {
	cases := []string{
		"{\"x\":\"a\",\"x\":\"b\"}",
		"{\"x\":null}",
		"{\"x\":[]}",
		"{\"x\":{\"one\":\"a\",\"other\":\"b\",\"other\":\"c\"}}",
		"{\"x\":{\"other\":\"only\"}}",
		"{\"x\":{\"one\":\"a\",\"other\":\"b\",\"few\":\"c\"}}",
		"{\"x\":\"{user.name}\"}",
		"{\"x\":\"unbalanced }\"}",
		"{\"x\":\"{a}\"} {}",
		"{\"../x\":\"bad\"}",
		"{\"x\":\"" + string([]byte{0xff}) + "\"}",
		"{\"x\":\"" + strings.Repeat("a", maxPattern+1) + "\"}",
		strings.Repeat(" ", maxCatalogSize+1),
	}
	for i, input := range cases {
		if _, err := Load(data(input, "{}"), testConfig()); !errors.Is(err, ErrCatalog) {
			t.Errorf("case %d accepted: %v", i, err)
		}
	}
	if _, err := Load(data("{\"x\":\"{name}\"}", "{\"x\":\"{other}\"}"), testConfig()); !errors.Is(err, ErrCatalog) {
		t.Fatal("placeholder mismatch accepted", err)
	}
	f := data("{}", "{}")
	f["link.json"] = &fstest.MapFile{Mode: fs.ModeSymlink}
	if _, err := Load(f, testConfig()); !errors.Is(err, ErrCatalog) {
		t.Fatal("symlink accepted", err)
	}
}

type malicious struct{}

func (malicious) String() string { panic("must not be called") }

func TestInterpolationAndEscaping(t *testing.T) {
	c, err := Load(data("{\"x\":\"{{{name}}}\"}", "{\"x\":\"{{{name}}}\"}"), testConfig())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.T(language.English, "x", Params{"name": malicious{}}); !errors.Is(err, ErrArgument) {
		t.Fatal(err)
	}
	if _, err := c.T(language.English, "x", nil); !errors.Is(err, ErrArgument) {
		t.Fatal(err)
	}
	got, err := c.T(language.English, "x", Params{"name": "<script>alert(1)</script>"})
	if err != nil || got != "{<script>alert(1)</script>}" {
		t.Fatal(got, err)
	}
	tpl := template.Must(template.New("safe").Parse("{{.}}"))
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, got); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "<script>") {
		t.Fatal("template did not escape")
	}
	p, err := compilePattern(strings.Repeat("{a}", 20))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.render(Params{"a": strings.Repeat("x", 8192)}, nil); !errors.Is(err, ErrArgument) {
		t.Fatal("output cap missing", err)
	}
}

func TestResolve(t *testing.T) {
	c, err := Load(data("{}", "{}"), testConfig())
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		trusted string
		header  string
		want    string
	}{
		{"", "", "en"},
		{"", "ar-AE, en;q=0.5", "ar"},
		{"", "en-GB;q=0.4, AR;q=0.9", "ar"},
		{"", "ar;q=0, *;q=0.5", "en"},
		{"", "en;q=0, *;q=1", "ar"},
		{"", "*;q=0, ar;q=1", "ar"},
		{"", "ar;q=1.5,en", "en"},
		{"", "ar;q=0.1234", "en"},
		{"", "fr-FR", "en"},
		{"ar", "en", "ar"},
		{"../ar", "en", "en"},
	}
	for _, tc := range cases {
		got, err := c.Resolve(tc.trusted, tc.header)
		if got.String() != tc.want || err != nil {
			t.Errorf("%q: got %s %v want %s", tc.header, got, err, tc.want)
		}
	}
	if _, err := c.Resolve("", "*;q=0"); !errors.Is(err, ErrNotAcceptable) {
		t.Fatal(err)
	}
	if _, err := c.Resolve("ar", strings.Repeat("a", 4097)); !errors.Is(err, ErrHeader) {
		t.Fatal(err)
	}
	cfg := Config{Default: "en", Supported: []string{"en", "ar", "ar-AE"}}
	f := data("{}", "{}")
	f["ar-AE.json"] = &fstest.MapFile{Data: []byte("{}")}
	c, err = Load(f, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ h, want string }{
		{"ar;q=1, ar-AE;q=0", "ar"},
		{"ar;q=0, ar-AE;q=1", "ar-AE"},
		{"ar-AE", "ar-AE"},
	} {
		got, err := c.Resolve("", tc.h)
		if err != nil || got.String() != tc.want {
			t.Error(tc, got, err)
		}
	}
}

func TestReloadAndOverlay(t *testing.T) {
	ctx := context.Background()
	c := testCatalog(t)
	s, err := NewStore(c)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Reload(ctx, data("bad", "{}"), testConfig()); err == nil || s.Snapshot() != c {
		t.Fatal("invalid reload changed snapshot")
	}
	overlay := fstest.MapFS{"en.json": &fstest.MapFile{Data: []byte("{\"orders.greeting\":\"Welcome, {name}\"}")}}
	tenant, err := c.Overlay(ctx, overlay)
	if err != nil {
		t.Fatal(err)
	}
	set, err := NewTenantSet(map[string]*Catalog{"tenantA": tenant, "tenantB": c})
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{"tenantA": "Welcome, Ali", "tenantB": "Hello, Ali"} {
		cat, ok := set.Catalog(id)
		if !ok {
			t.Fatal(id)
		}
		got, err := cat.T(language.English, "orders.greeting", Params{"name": "Ali"})
		if err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				got, err := s.T(language.English, "orders.greeting", Params{"name": "Ali"})
				if err != nil || (got != "Hello, Ali" && got != "Hi, Ali") {
					t.Errorf("inconsistent snapshot %q %v", got, err)
					return
				}
			}
		}()
	}
	for range 20 {
		if err := s.Reload(ctx, data("{\"orders.greeting\":\"Hi, {name}\"}", "{\"orders.greeting\":\"مرحباً، {name}\"}"), testConfig()); err != nil {
			t.Error(err)
		}
	}
	wg.Wait()
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.Reload(cancelled, data("{}", "{}"), testConfig()); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestFormattingAndJob(t *testing.T) {
	n := testNumber(t, "1234.995")
	scale := 2
	for _, tc := range []struct {
		t    language.Tag
		want string
	}{
		{language.English, "1,235.00"},
		{language.Arabic, "١٬٢٣٥٫٠٠"},
	} {
		got, err := FormatNumber(tc.t, n, NumberOptions{Scale: &scale, Group: true})
		if got != tc.want || err != nil {
			t.Fatal(got, err)
		}
	}
	got, err := FormatCurrency(language.English, n, "AED", NumberOptions{Scale: &scale})
	if got != "1235.00\u00a0AED" || err != nil {
		t.Fatal(got, err)
	}
	got, err = FormatDate(language.MustParse("en-GB"), time.Date(2026, 12, 14, 23, 0, 0, 0, time.UTC), time.FixedZone("UTC+4", 4*3600))
	if got != "15/12/2026" || err != nil {
		t.Fatal(got, err)
	}
	ctx, err := JobLocale("ar").Context(context.Background(), testCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	res, err := FormatValidation(ctx, "validation.failed", []Violation{{Field: "name", Key: "validation.required", Args: Params{"field": "الاسم"}}})
	if err != nil || len(res.Errors["name"]) != 1 || res.Errors["name"][0] != "حقل الاسم مطلوب." {
		t.Fatal(res, err)
	}
}

func FuzzCatalog(f *testing.F) {
	f.Add("{\"hello\":\"Hello {name}\"}")
	f.Add("{\"x\":\"a\",\"x\":\"b\"}")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > maxCatalogSize+1 {
			t.Skip()
		}
		_, _ = Load(data(s, "{}"), testConfig())
	})
}

func FuzzPattern(f *testing.F) {
	f.Add("{{{name}}}")
	f.Add("{name")
	f.Fuzz(func(t *testing.T, s string) {
		p, err := compilePattern(s)
		if err == nil {
			_, _ = p.render(Params{"name": s}, nil)
		}
	})
}

func FuzzHeader(f *testing.F) {
	c := testCatalog(f)
	f.Add("ar-AE,en;q=0.5")
	f.Add("*;q=0")
	f.Fuzz(func(t *testing.T, s string) {
		got, err := c.Resolve("", s)
		if err == nil && !c.Supports(got) {
			t.Fatal("resolver escaped allowlist")
		}
	})
}

func BenchmarkLoad(b *testing.B) {
	for range b.N {
		if _, err := Load(os.DirFS("testdata/lang"), testConfig()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTranslate(b *testing.B) {
	c := testCatalog(b)
	args := Params{"name": "Ali"}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := c.T(language.Arabic, "orders.greeting", args); err != nil {
				b.Error(err)
			}
		}
	})
}

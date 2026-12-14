package localization

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/text/language"
)

var (
	ErrConfig        = errors.New("localization: invalid configuration")
	ErrCatalog       = errors.New("localization: invalid catalog")
	ErrMissingKey    = errors.New("localization: missing key")
	ErrArgument      = errors.New("localization: invalid argument")
	ErrMessageKind   = errors.New("localization: wrong message kind")
	ErrHeader        = errors.New("localization: invalid language header")
	ErrNotAcceptable = errors.New("localization: no acceptable locale")
	ErrLocale        = errors.New("localization: unsupported locale")
)

const (
	maxLocales     = 64
	maxCatalogSize = 1 << 20
	maxKeys        = 4096
	maxPattern     = 8192
	maxParams      = 64
	maxOutput      = 64 << 10
)

var tagSyntax = regexp.MustCompile("^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$")
var keySyntax = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$")
var argSyntax = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]{0,63}$")

// Config describes the trusted application locale allowlist. Files live at
// the supplied filesystem root and are named by canonical tag, e.g. ar-AE.json.
type Config struct {
	Default        string
	Supported      []string
	Fallback       string
	HeaderMaxBytes int
}

type settings struct {
	tags     []language.Tag
	byName   map[string]language.Tag
	def      language.Tag
	fallback language.Tag
	max      int
}

func ParseLocale(s string) (language.Tag, error) {
	if len(s) > 63 || !tagSyntax.MatchString(s) {
		return language.Und, ErrLocale
	}
	t, err := language.Parse(s)
	if err != nil || t == language.Und {
		return language.Und, ErrLocale
	}
	return t, nil
}

func base(t language.Tag) string {
	b, _, _ := t.Raw()
	return b.String()
}

func supportedLanguage(t language.Tag) bool {
	s, _ := t.Script()
	return base(t) == "ar" && s.String() == "Arab" || base(t) == "en" && s.String() == "Latn"
}

func normalize(c Config) (settings, error) {
	s := settings{byName: make(map[string]language.Tag), max: c.HeaderMaxBytes}
	if s.max == 0 {
		s.max = 4096
	}
	if s.max < 1 || s.max > 16384 || len(c.Supported) < 1 || len(c.Supported) > maxLocales {
		return s, ErrConfig
	}
	for _, raw := range c.Supported {
		t, err := ParseLocale(raw)
		if err != nil || !supportedLanguage(t) {
			return s, fmt.Errorf("%w: only English and Arabic catalog languages are supported", ErrConfig)
		}
		name := t.String()
		if _, exists := s.byName[name]; exists {
			return s, fmt.Errorf("%w: duplicate locale", ErrConfig)
		}
		s.byName[name] = t
		s.tags = append(s.tags, t)
	}
	d, err := ParseLocale(c.Default)
	if err != nil {
		return s, ErrConfig
	}
	var ok bool
	if s.def, ok = s.byName[d.String()]; !ok {
		return s, fmt.Errorf("%w: default not in allowlist", ErrConfig)
	}
	s.fallback = s.def
	if c.Fallback != "" {
		f, err := ParseLocale(c.Fallback)
		if err != nil {
			return s, ErrConfig
		}
		if s.fallback, ok = s.byName[f.String()]; !ok {
			return s, fmt.Errorf("%w: fallback not in allowlist", ErrConfig)
		}
	}
	// Default wins ties; all other ties preserve configured ordering.
	for i, t := range s.tags {
		if t == s.def {
			copy(s.tags[1:i+1], s.tags[:i])
			s.tags[0] = t
			break
		}
	}
	return s, nil
}

func IsRTL(t language.Tag) bool {
	s, _ := t.Script()
	return s.String() == "Arab"
}

type localeKey struct{}
type translatorKey struct{}

func WithLocale(ctx context.Context, locale language.Tag) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

func Locale(ctx context.Context) (language.Tag, bool) {
	t, ok := ctx.Value(localeKey{}).(language.Tag)
	return t, ok
}

// WithTranslator binds a translator to a request or job, not to global state.
func WithTranslator(ctx context.Context, t Translator) context.Context {
	return context.WithValue(ctx, translatorKey{}, t)
}

func From(ctx context.Context) (Translator, bool) {
	t, ok := ctx.Value(translatorKey{}).(Translator)
	return t, ok
}

// T translates using the request's locale and translator. Catalog and Store
// interpret language.Und as the configured default locale.
func T(ctx context.Context, key string, args Params) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	tr, ok := From(ctx)
	if !ok {
		return "", ErrConfig
	}
	t, _ := Locale(ctx)
	return tr.T(t, key, args)
}

// JobLocale is the explicit, JSON-serializable locale field for a job.
type JobLocale string

func (j JobLocale) Context(ctx context.Context, c *Catalog) (context.Context, error) {
	t, err := ParseLocale(string(j))
	if err != nil || !c.Supports(t) {
		return ctx, ErrLocale
	}
	return WithTranslator(WithLocale(ctx, t), c), nil
}

// ConfigFromEnv reads only package settings using the caller's lookup function.
func ConfigFromEnv(get func(string) string) (Config, error) {
	c := Config{Default: get("I18N_DEFAULT_LOCALE"), Fallback: get("I18N_FALLBACK_LOCALE")}
	if c.Default == "" {
		c.Default = "en"
	}
	raw := get("I18N_SUPPORTED_LOCALES")
	if raw == "" {
		raw = c.Default
	}
	for _, t := range strings.Split(raw, ",") {
		c.Supported = append(c.Supported, strings.TrimSpace(t))
	}
	if raw := get("I18N_HEADER_MAX_BYTES"); raw != "" {
		n, err := parseHeaderLimit(raw)
		if err != nil {
			return c, err
		}
		c.HeaderMaxBytes = n
	}
	// Missing keys are always strict; noncritical UIs explicitly use TextOrKey.
	if p := get("I18N_MISSING_KEY_POLICY"); p != "" && p != "error" {
		return c, ErrConfig
	}
	_, err := normalize(c)
	return c, err
}

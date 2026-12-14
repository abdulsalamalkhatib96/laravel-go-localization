package middleware

import (
	"net/http"
	"strings"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	"golang.org/x/text/language"
)

// Resolver supplies an authenticated user preference or an explicitly
// enabled, validated route/cookie preference. Return "" when absent.
type Resolver func(*http.Request) string

type Options struct {
	Snapshot   func() *i18n.Catalog
	Preference Resolver
	// PublicHeaderOnly opts into public header-based negotiation. The default
	// is private/no-store. A preference callback always forces private mode.
	PublicHeaderOnly bool
}

func New(opt Options) (func(http.Handler) http.Handler, error) {
	if opt.Snapshot == nil || opt.Snapshot() == nil {
		return nil, i18n.ErrConfig
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := opt.Snapshot()
			if c == nil {
				w.Header().Set("Cache-Control", "private, no-store")
				http.Error(w, "Localization unavailable", http.StatusInternalServerError)
				return
			}
			trusted := ""
			if opt.Preference != nil {
				trusted = opt.Preference(r)
			}
			// Check each header value and aggregate size before joining.
			h := r.Header.Values("Accept-Language")
			size := 0
			for _, v := range h {
				size += len(v) + 1
				if size > 16385 {
					w.Header().Set("Cache-Control", "private, no-store")
					http.Error(w, "Invalid language header", http.StatusBadRequest)
					return
				}
			}
			t, err := c.Resolve(trusted, strings.Join(h, ","))
			if err != nil {
				code := http.StatusBadRequest
				if err == i18n.ErrNotAcceptable {
					code = http.StatusNotAcceptable
				}
				w.Header().Set("Cache-Control", "private, no-store")
				http.Error(w, "Language negotiation failed", code)
				return
			}
			ApplyHeaders(w.Header(), t, opt.PublicHeaderOnly && opt.Preference == nil)
			ctx := i18n.WithTranslator(i18n.WithLocale(r.Context(), t), c)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}, nil
}

// ApplyHeaders preserves existing Vary values. It does not mark responses
// public or override a caller's stricter cache policy.
func ApplyHeaders(h http.Header, locale language.Tag, headerOnly bool) {
	h.Set("Content-Language", locale.String())
	if !headerOnly {
		h.Set("Cache-Control", "private, no-store")
		return
	}
	for _, line := range h.Values("Vary") {
		for _, part := range strings.Split(line, ",") {
			part = strings.TrimSpace(part)
			if part == "*" || strings.EqualFold(part, "Accept-Language") {
				return
			}
		}
	}
	h.Add("Vary", "Accept-Language")
}

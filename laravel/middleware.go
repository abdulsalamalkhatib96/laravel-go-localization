package laravel

import (
	"errors"
	"net/http"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	"github.com/abdulsalamalkhatib96/laravel-go-localization/middleware"
	"go.laravel.com/web"
)

// Middleware binds one immutable catalog snapshot and locale to a native
// Laravel request. Install it after authentication when using Preference or
// SelectCatalog. Do not install it twice on the same request path.
type Middleware struct {
	// Preference must return a trusted user preference or validated route/cookie
	// locale, never an arbitrary query parameter.
	Preference func(*web.Request) string
	// SelectCatalog must authorize tenant identity before returning a catalog.
	// An error or nil catalog fails closed instead of falling back to another tenant.
	SelectCatalog    func(*web.Request) (*i18n.Catalog, error)
	PublicHeaderOnly bool
}

var _ web.Middleware = Middleware{}

func (m Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	var c *i18n.Catalog
	if m.SelectCatalog != nil {
		var err error
		c, err = m.SelectCatalog(r)
		if err != nil || c == nil {
			return unavailable()
		}
	} else {
		c = From(r).Snapshot()
	}
	if c == nil {
		return unavailable()
	}
	trusted := ""
	if m.Preference != nil {
		trusted = m.Preference(r)
	}
	tag, err := c.ResolveHeaders(trusted, r.Header.Values("Accept-Language"))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, i18n.ErrNotAcceptable) {
			status = http.StatusNotAcceptable
		}
		return web.Text("Language negotiation failed").WithStatus(status).
			WithHeader("Cache-Control", "private, no-store")
	}
	ctx := i18n.WithTranslator(i18n.WithLocale(r.Context(), tag), c)
	res := next(r.WithContext(ctx))
	if res == nil {
		return unavailable()
	}
	if res.Header == nil {
		res.Header = make(http.Header)
	}
	middleware.ApplyHeaders(res.Header, tag, m.PublicHeaderOnly && m.Preference == nil && m.SelectCatalog == nil)
	return res
}

func unavailable() *web.Response {
	return web.Text("Localization unavailable").WithStatus(http.StatusInternalServerError).
		WithHeader("Cache-Control", "private, no-store")
}

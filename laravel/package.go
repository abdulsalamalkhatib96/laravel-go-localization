// Package laravel integrates localization with official Laravel Go v0.3.0.
// The adapter is experimental while Laravel Go is pre-1.0.
package laravel

import (
	"context"
	"io/fs"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	framework "go.laravel.com"
	"golang.org/x/text/language"
)

// Package installs an application-scoped catalog service. CatalogFS must be
// a trusted, rooted filesystem, preferably an embedded filesystem.
type Package struct {
	CatalogFS        fs.FS
	Config           *i18n.Config
	AutoWeb          bool
	AutoAPI          bool
	PublicHeaderOnly bool
}

var _ framework.Package = Package{}

func (p Package) Register(r *framework.Registrar) error {
	var cfg i18n.Config
	if p.Config == nil {
		var err error
		cfg, err = i18n.ConfigFromEnv(func(key string) string {
			return r.Env().String(key, "")
		})
		if err != nil {
			return err
		}
	} else {
		cfg = *p.Config
	}
	catalog, err := i18n.Load(p.CatalogFS, cfg)
	if err != nil {
		return err
	}
	store, err := i18n.NewStore(catalog)
	if err != nil {
		return err
	}
	r.Services(&Service{store: store})
	if p.AutoWeb || p.AutoAPI {
		r.Middleware(func(m *framework.Middleware) {
			mw := Middleware{PublicHeaderOnly: p.PublicHeaderOnly}
			if p.AutoWeb {
				m.Web.Append(mw)
			}
			if p.AutoAPI {
				m.API.Append(mw)
			}
		})
	}
	return nil
}

// Service owns the catalog store for one Laravel application.
type Service struct {
	store *i18n.Store
}

// From requires a Laravel application context with Package installed.
// Like Laravel ServicesOf, it panics if the service was not registered.
func From(ctx context.Context) *Service {
	return framework.ServicesOf[*Service](ctx)
}

func (s *Service) Snapshot() *i18n.Catalog {
	return s.store.Snapshot()
}

func (s *Service) Reload(ctx context.Context, fsys fs.FS, cfg i18n.Config) error {
	return s.store.Reload(ctx, fsys, cfg)
}

// BindJob restores a serialized locale against a fresh catalog snapshot.
// For tenant-scoped jobs, select the authorized tenant catalog first and
// use locale.Context directly instead of binding the application catalog.
func BindJob(ctx context.Context, locale i18n.JobLocale) (context.Context, error) {
	return locale.Context(ctx, From(ctx).Snapshot())
}

// T uses the request/job snapshot when available; otherwise it uses the
// registered application service and default locale.
func T(ctx context.Context, key string, args i18n.Params) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, ok := i18n.From(ctx); !ok {
		ctx = i18n.WithTranslator(ctx, From(ctx).Snapshot())
	}
	return i18n.T(ctx, key, args)
}

func Plural(ctx context.Context, key string, count i18n.Number, args i18n.Params) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	tr, ok := i18n.From(ctx)
	if !ok {
		tr = From(ctx).Snapshot()
	}
	tag, ok := i18n.Locale(ctx)
	if !ok {
		tag = language.Und
	}
	return tr.Plural(tag, key, count, args)
}

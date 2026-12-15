package consumer

import (
	"embed"
	"io/fs"
	"testing"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	localization "github.com/abdulsalamalkhatib96/laravel-go-localization/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

//go:embed lang/*.json
var catalogs embed.FS

// This example is also copied unchanged into a fresh consumer module by CI.
func TestConsumer(t *testing.T) {
	dir, err := fs.Sub(catalogs, "lang")
	if err != nil {
		t.Fatal(err)
	}
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{localization.Package{
			CatalogFS: dir,
			Config:    &i18n.Config{Default: "en", Supported: []string{"en", "ar"}},
			AutoAPI:   true,
		}},
		Routes: framework.Routes{API: func(r *routing.Router, _ *config.Config) {
			r.Get("/hello", func(req *web.Request) *web.Response {
				message, err := localization.T(req, "hello", i18n.Params{"name": "Ali"})
				if err != nil {
					return web.Text("translation failed").WithStatus(500)
				}
				return web.Text(message)
			})
		}},
	})
	client.WithHeader("Accept-Language", "ar-AE").Get("/api/hello").
		AssertOK().AssertHeader("Content-Language", "ar").AssertSee("مرحباً، Ali")
	client.WithHeader("Accept-Language", "en-GB").Get("/api/hello").
		AssertOK().AssertHeader("Content-Language", "en").AssertSee("Hello, Ali")
}

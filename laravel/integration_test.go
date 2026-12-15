package laravel_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
	localization "github.com/abdulsalamalkhatib96/laravel-go-localization/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func options(p localization.Package) framework.Options {
	return framework.Options{
		Packages: []framework.Package{p},
		Routes: framework.Routes{API: func(r *routing.Router, _ *config.Config) {
			r.Get("/greeting", func(req *web.Request) *web.Response {
				msg, err := localization.T(req, "orders.greeting", i18n.Params{"name": "Ali"})
				if err != nil {
					return web.Text("translation failed").WithStatus(500)
				}
				return web.Text(msg)
			})
			r.Get("/validation", func(req *web.Request) *web.Response {
				return localization.Validation(req, "validation.failed", []i18n.Violation{
					{Field: "name", Key: "validation.required", Args: i18n.Params{"field": "name"}},
				})
			})
		}},
	}
}

func TestNativeRequestAndJob(t *testing.T) {
	p := localization.Package{
		CatalogFS:        os.DirFS("../testdata/lang"),
		Config:           &i18n.Config{Default: "en", Supported: []string{"en", "ar"}},
		AutoAPI:          true,
		PublicHeaderOnly: true,
	}
	client := laraveltest.New(t, options(p))
	negotiated := client.WithHeader("Accept-Language", "ar").Get("/api/greeting")
	negotiated.AssertOK().AssertHeader("Content-Language", "ar").AssertSee("Ali")
	// Vary is a list-valued HTTP field. Laravel's CORS middleware prepends
	// Origin as a separate field line; Header.Get sees only the first line.
	// Assert both tokens rather than changing actual caching behavior.
	for _, want := range []string{"Origin", "Accept-Language"} {
		found := false
		for _, line := range negotiated.Header.Values("Vary") {
			for _, token := range strings.Split(line, ",") {
				if strings.EqualFold(strings.TrimSpace(token), want) {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("missing Vary token %q in %v", want, negotiated.Header.Values("Vary"))
		}
	}
	en := client.WithHeader("Accept-Language", "en").Get("/api/greeting")
	en.AssertOK().AssertHeader("Content-Language", "en").AssertSee("Hello, Ali")
	ar := client.WithHeader("Accept-Language", "ar").Get("/api/greeting")
	if !strings.Contains(ar.Body, "مرحباً") {
		t.Fatalf("Arabic catalog was not used: %s", ar.Body)
	}
	res := client.WithHeader("Accept-Language", "ar").Get("/api/validation")
	res.AssertStatus(http.StatusUnprocessableEntity).AssertHeaderContains("Cache-Control", "private")
	var body i18n.ValidationResponse
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Errors["name"]) != 1 || !strings.Contains(body.Errors["name"][0], "مطلوب") {
		t.Fatalf("unexpected validation response: %+v", body)
	}
	client.WithHeader("Accept-Language", "*;q=0").Get("/api/greeting").
		AssertStatus(http.StatusNotAcceptable).AssertHeaderContains("Cache-Control", "private")

	ctx, err := localization.BindJob(client.Context(), i18n.JobLocale("ar"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := localization.T(ctx, "orders.greeting", i18n.Params{"name": "Ali"})
	if err != nil || !strings.Contains(got, "مرحباً") {
		t.Fatalf("unexpected job result: %q %v", got, err)
	}
	if _, err := localization.BindJob(client.Context(), i18n.JobLocale("fr")); !errors.Is(err, i18n.ErrLocale) {
		t.Fatalf("expected unsupported job locale, got %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := localization.T(cancelled, "orders.greeting", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func TestNativePrivatePreferenceAndTenantFailure(t *testing.T) {
	p := localization.Package{
		CatalogFS: os.DirFS("../testdata/lang"),
		Config:    &i18n.Config{Default: "en", Supported: []string{"en", "ar"}},
	}
	o := options(p)
	o.Middleware = func(m *framework.Middleware, _ *config.Config) {
		m.API.Append(localization.Middleware{
			Preference:       func(_ *web.Request) string { return "ar" },
			PublicHeaderOnly: true,
		})
	}
	client := laraveltest.New(t, o)
	client.WithHeader("Accept-Language", "en").Get("/api/greeting").AssertOK().
		AssertHeader("Content-Language", "ar").AssertHeaderContains("Cache-Control", "private").AssertSee("Ali")

	o.Middleware = func(m *framework.Middleware, _ *config.Config) {
		m.API.Append(localization.Middleware{
			SelectCatalog: func(_ *web.Request) (*i18n.Catalog, error) {
				return nil, errors.New("tenant not authorized")
			},
		})
	}
	laraveltest.New(t, o).Get("/api/greeting").AssertStatus(http.StatusInternalServerError).
		AssertHeaderContains("Cache-Control", "private")
}

type localizedJob struct {
	Locale i18n.JobLocale
	Want   string
}

func (j localizedJob) Handle(ctx context.Context) error {
	ctx, err := localization.BindJob(ctx, j.Locale)
	if err != nil {
		return err
	}
	got, err := localization.T(ctx, "orders.greeting", i18n.Params{"name": "Ali"})
	if err != nil {
		return err
	}
	if got != j.Want {
		return errors.New("worker used an unexpected locale")
	}
	return nil
}

// laraveltest.Attempt invokes the real registered queue's encode and execution
// pipeline, not a mock translator or a direct call to Handle.
func TestSerializedJobLocale(t *testing.T) {
	o := options(localization.Package{
		CatalogFS: os.DirFS("../testdata/lang"),
		Config:    &i18n.Config{Default: "en", Supported: []string{"en", "ar"}},
	})
	o.Jobs = []any{localizedJob{}}
	client := laraveltest.New(t, o)
	client.Attempt(localizedJob{Locale: "ar", Want: "مرحباً، Ali"}).AssertSucceeded()
	client.Attempt(localizedJob{Locale: "en", Want: "Hello, Ali"}).AssertSucceeded()
	client.Attempt(localizedJob{Locale: "fr"}).AssertFailed()
}

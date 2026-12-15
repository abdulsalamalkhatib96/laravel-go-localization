# Official Laravel Go adapter

Experimental adapter for `go.laravel.com v0.3.0`, requiring Go 1.27.5 or newer compatible patch releases.

Register the package in your application's `laravel.Options.Packages`:

```go
import (
    i18n "github.com/abdulsalamalkhatib96/laravel-go-localization"
    localization "github.com/abdulsalamalkhatib96/laravel-go-localization/laravel"
    framework "go.laravel.com"
)

// CatalogFS is your embedded or securely rooted catalog FS.
packages := []framework.Package{
    localization.Package{
        CatalogFS: catalogFS,
        Config: &i18n.Config{Default: "en", Supported: []string{"en", "ar"}},
        AutoAPI: true,
    },
}
```

Omit Config to read the I18N_* environment settings from Laravel's environment. Missing/invalid catalogs abort registration. The service is application-scoped, and each request captures one immutable snapshot. Use `localization.T(req, "orders.greeting", i18n.Params{"name": "Ali"})` or `localization.Plural(req, key, number, params)` from a native web handler. Use `localization.From(ctx).Reload(ctx, trustedFS, cfg)` to publish a new snapshot.

For authenticated user/cookie/route preferences or tenant selection, leave AutoAPI and AutoWeb off and append `localization.Middleware{Preference: trustedPreference, SelectCatalog: authorizedCatalog}` to the appropriate application middleware stack **after** authentication and tenant authorization. Callback values must come from trusted application state. Do not reuse arbitrary query parameters. A failed tenant selection fails closed. Private/no-store is the default; opt into PublicHeaderOnly only when Accept-Language is the sole variation and the response is truly public.

For JSON 422 responses, pass explicit machine-readable violations to `localization.Validation(req, "validation.failed", violations)`. Laravel v0.3.0 renders rule identities into text before its final InputError, so automatic reverse-parsing of arbitrary upstream errors is intentionally not implemented.

Jobs must serialize a locale explicitly (and authorized tenant identity if relevant), then bind via `localization.BindJob(ctx, locale)` in the worker. Tenant workers should select the authorized catalog and use `locale.Context(ctx, catalog)`. Do not serialize a translator or request context.

Template strings are plain text; use the host template engine's automatic HTML escaping and do not mark translations safe/trusted HTML.

For a clean pinned framework smoke test run `cd examples/laravel && go mod tidy && go test ./...`. Native adapter integration tests are in `laravel/`; run from the repository root.

A runnable example with embedded catalogs and real native requests is available at `examples/laravel-consumer`. Run `go test -v ./examples/laravel-consumer` from the repository root. The same code is tested as a fresh external consumer in CI.

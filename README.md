# laravel-go-localization

A concurrent-safe localization core for Go and official Laravel Go applications. The v1 core supports Arabic and English. The Laravel Go adapter is experimental.

## Quick start

```go
catalog, err := localization.Load(os.DirFS("lang"), localization.Config{
    Default: "en", Supported: []string{"en", "ar"},
})
if err != nil { return err }
text, err := catalog.T(language.Arabic, "orders.greeting", localization.Params{"name": "Ali"})
```

Use a trusted filesystem (prefer embed.FS or os.Root.FS). Never use request input to select a filesystem root. Run the embedded demo: `go run ./examples/basic`. Run the catalog checker: `go run ./cmd/langcheck -dir testdata/lang -locales en,ar`.

### Official Laravel Go

Register `laravel.Package` with `laravel.Options.Packages`; see [native integration guide](docs/laravel.md). Requires Go 1.27.5 or a newer compatible patched toolchain. Run the embedded native Laravel example with `go test -v ./examples/laravel-consumer`. See [verification gates](docs/verification.md).

### Features

- Immutable validated JSON catalogs, typed sentinel errors, strict message grammar, no global locale state.
- BCP 47 allowlist and Accept-Language negotiation, context-bound translation, Arabic/English exact cardinal rules.
- Bounded interpolation, decimal and numeric date formatting, explicit ISO currency code and rounding, validation response formatter.
- Standard net/http middleware, request/job locale propagation, atomic reload, immutable tenant overlays, deterministic lint diagnostics.

### Limits

Arabic and English support exact cardinal rules and standalone integer ordinal categories via `OrdinalCategory`. No ICU MessageFormat, locale calendar, automated HTML trust, remote catalog fetching or arbitrary locale files. Region-specific number-system overrides are not implemented. The experimental official Laravel Go adapter targets go.laravel.com v0.3.0; see [integration guide](docs/laravel.md). See COMPATIBILITY.md and docs/.

Install the core with `go get github.com/abdulsalamalkhatib96/laravel-go-localization@v1.0.0`.

## License

[MIT](LICENSE). Third-party dependencies retain their own terms.

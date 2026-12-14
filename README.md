# laravel-go-localization

A concurrent-safe localization core for Go and official Laravel Go applications. **Unreleased development snapshot**, not a production-certified release.

## Quick start

```go
catalog, err := localization.Load(os.DirFS("lang"), localization.Config{
    Default: "en", Supported: []string{"en", "ar"},
})
if err != nil { return err }
text, err := catalog.T(language.Arabic, "orders.greeting", localization.Params{"name": "Ali"})
```

Use a trusted filesystem (prefer embed.FS or os.Root.FS). Never use request input to select a filesystem root. Run the embedded demo: `go run ./examples/basic`. Run the catalog checker: `go run ./cmd/langcheck -dir testdata/lang -locales en,ar`.

### Features

- Immutable validated JSON catalogs, typed sentinel errors, strict message grammar, no global locale state.
- BCP 47 allowlist and Accept-Language negotiation, context-bound translation, Arabic/English exact cardinal rules.
- Bounded interpolation, decimal and numeric date formatting, explicit ISO currency code and rounding, validation response formatter.
- Standard net/http middleware, request/job locale propagation, atomic reload, immutable tenant overlays, deterministic lint diagnostics.

### Limits

Only Arabic and English cardinal rules are implemented; no ICU MessageFormat, ordinal rules, locale calendar, automated HTML trust, remote catalog fetching or arbitrary locale files. Region-specific number-system overrides are not implemented. The official framework adapter requires successful compatibility validation against the pinned upstream. See COMPATIBILITY.md and docs/.

No release tags until the required CI gates and owner approval.

## License

MIT proposed; owner/dependency license approval is a release gate.

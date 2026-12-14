# Compatibility

The official starter at its 0.x branch requires `go.laravel.com v0.3.0`. The upstream source at [v0.3.0](https://github.com/laravel/go-framework/tree/v0.3.0) declares `module go.laravel.com` and `go 1.27`; older main docs may show the previous GitHub module path. The core is independent of Laravel and pins golang.org/x/text v0.44.0 (the version used by the tagged framework). Arabic and English cardinal rules are implemented directly from CLDR 49 for exact decimal operands.

| Target | Pin | Verification |
|---|---|---|
| Core | Go 1.27, x/text v0.44.0 | CI required |
| Official Laravel Go | go.laravel.com v0.3.0 | Tagged source inspected; clean compile pending |

Local environment Go 1.23.2 has no module-proxy DNS access. No successful local Go 1.27 compile, race run, benchmark or vulnerability scan is claimed. Release approval and CI remain mandatory. No Goravel or PHP compatibility claim.

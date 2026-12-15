# Compatibility

The official framework tag [v0.3.0](https://github.com/laravel/go-framework/tree/v0.3.0) declares module `go.laravel.com` and Go 1.27. Older documentation can use a different import path. The independent localization package pins golang.org/x/text v0.44.0. The optional native Laravel adapter imports only official APIs and is experimental while Laravel Go is pre-1.0.

| Target | Pin | Verification |
|---|---|---|
| Core | Go 1.27.5, x/text v0.44.0 | Previous 1.27.0 and 1.27.4 Linux builds, race tests, examples and lint passed; patched-toolchain CI required |
| Official Laravel Go | go.laravel.com v0.3.0 | Clean pinned upstream smoke test passed; native adapter integration CI required |

The initial CI vulnerability scan on Go 1.27.4 reported [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052) and [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038). Both are fixed in Go 1.27.5. The minimum toolchain was therefore raised and the scan must be rerun; no suppression is used.

Arabic and English cardinal rules use CLDR 49 exact decimal operands. No Goravel or PHP compatibility claim. Release approval and final CI remain mandatory.

The current main branch also pins x/net v0.64.0 to address GO-2026-7051 and GO-2026-7052 independently of the standard library toolchain. Integer ordinal selection is a separate API from cardinal interpolation.

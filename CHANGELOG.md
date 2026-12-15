# Changelog

## Unreleased

- Initial localization core, bounded loader and interpolation, locale resolver, Arabic/English plurals, formatting, context and HTTP integration.
- Immutable overlays and atomic reload, lint CLI, fixtures, documentation and tests.
- Experimental official Laravel Go v0.3.0 adapter with service registration, native middleware, explicit validation JSON and job integration.
- Enforced Go 1.27.5 minimum to address the reported standard-library vulnerabilities; bounded Accept-Language range count and aggregate header parsing.
- Final CI, security gate and release approval pending.
- Added exact integer ordinal categories for Arabic and English. Non-integral positions return ErrArgument.
- Updated x/net to v0.64.0 and x/crypto to v0.60.0. The prior x/net version contained GO-2026-7051 and GO-2026-7052, with no reachable symbols reported in this module.
- Adopted MIT for the package source.

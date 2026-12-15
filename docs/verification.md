# Verification and release gates

## Conformance

The cardinal examples in cldr_conformance_test.go are drawn from the finite Arabic and English samples in Unicode CLDR release-49, [common/supplemental/plurals.xml](https://github.com/unicode-org/cldr/blob/release-49/common/supplemental/plurals.xml), blob b59084796f7bf0c21f56800e98da464d336d2c49. The tests expand the listed integer and fractional ranges and check negative inputs using absolute-value semantics. They are a scoped cardinal corpus, not a claim of complete ICU or full CLDR formatter conformance.

## Automated gates

- Go formatting, module tidy, vet, unit and native integration tests, race tests, basic sample and langcheck on Linux and macOS.
- Fuzz tests of catalogs, interpolation and Accept-Language; measured load/parallel-translation benchmarks; govulncheck.
- Official framework v0.3.0 smoke app, actual serialized job execution, and an external consumer retrieving the exact public commit.
- Security review of the trusted filesystem boundary, interpolation, header/cache policy, tenant isolation and atomic reload.

Results are attached to each specific commit in GitHub Actions. A successful govulncheck proves only that the scan did not identify a reachable known vulnerability at that time; dependency advisories and application-specific deployment risks still need review. Go 1.27.5 is the minimum patched toolchain. Do not use the earlier vulnerable 1.27.4.

## Release

Before publishing a tag, the owner must approve the license and release, review dependency licensing, confirm final CI success, and accept the documented scope and experimental Laravel Go adapter. Verify the tagged module independently in a clean consumer after approval; a pseudo-version check alone does not verify a future tag.

# Contributing

Use Go 1.27. Run gofmt, go mod tidy -diff, go vet ./..., go test ./..., go test -race ./..., langcheck and govulncheck before review. Include conformance and hostile-input tests for parser/negotiation changes. Do not add global locale state, arbitrary filesystem paths, dynamic expression evaluation or undocumented framework hooks. Keep dependency changes pinned and reviewed. Release tags require CI and owner approval.

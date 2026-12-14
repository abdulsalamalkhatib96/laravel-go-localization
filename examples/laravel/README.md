# Official Laravel Go compatibility smoke test

This clean nested module pins go.laravel.com v0.3.0. Run go mod tidy and go test ./... here before adding the native adapter. It intentionally has no dependency on the localization core yet. It verifies the actual tagged framework's package, service and request contracts. CI runs this as a separate job. No compatibility claim until this build passes.

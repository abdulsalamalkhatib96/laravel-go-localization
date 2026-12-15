# Clean Laravel Go consumer

This is a runnable integration example with embedded catalogs, the official Laravel Go adapter, and locale negotiation. From the repository root run:

    go test -v ./examples/laravel-consumer

The public-consumer CI job copies this directory into a fresh Go module and retrieves the tested public commit using normal Go module resolution. No local replace, fork, or patched module cache is used for the public check. This verifies the pre-release commit, not a release tag. A tagged version must be verified independently after release approval.

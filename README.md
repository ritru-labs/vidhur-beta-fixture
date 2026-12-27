# Vidhur supervised beta fixture

A small public Go project for Vidhur's acceptance runs. It has no third-party
dependencies and holds no credentials.

- `ids`: cleans up lists of identifiers from batch imports.
- Checks: `gofmt -l .`, `go vet ./...` and `go test -race -count=1 ./...`.
- Vidhur's changes arrive as draft pull requests from `vidhur/` branches. A
  person reads the change first, then starts the workflow "Protected Go fixture"
  by hand on that branch.

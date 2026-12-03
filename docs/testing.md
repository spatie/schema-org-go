---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `python3 scripts/check-docs.py` to execute every Go example in the README and guides. Run `python3 generator/generate.py` and check the generated diff before committing vocabulary changes.

CI runs on Linux, macOS and Windows.

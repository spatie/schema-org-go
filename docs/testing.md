---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `python3 scripts/check-docs.py` to execute every Go example in the README and guides. Run `python3 generator/generate.py` and check the generated diff before committing vocabulary changes.

Tests cover the generated vocabulary, scalar and nested values, datetimes, live children, identifiers, circular reference links, custom serializers, graph membership and visibility, type ordering, multi-type property precedence, script and nonce escaping, invalid values and direct-cycle errors. CI runs on Linux, macOS and Windows.

# Changelog

All notable changes will be documented here.

## v0.1.1 - 2026-12-03

- Keep reference identifiers in the active encoder so cyclic and deeply nested identifier collections return `ErrCycle`.
- Document reference identifier cycle and depth limits.

## v0.1.0 - 2026-12-02

- Port Schema.org's fluent builders, live nested entities, identifiers and references to Go.
- Generate 925 types, 1,529 property setters and 536 enumeration values from Schema.org 30.0.
- Add graphs, local node keys, visibility, custom contexts and multi-typed entities.
- Preserve custom serialization through embedded builders, nested properties and collections.
- Escape JSON-LD script content and CSP nonces, and return explicit encoding errors.
- Include PHP-aligned guides, executable documentation examples and cross-platform CI.

---
title: Introduction
weight: 1
---

`schema-org-go` provides a fluent builder for Schema.org types and their properties. The generated code comes from Schema.org's JSON-LD standards file, so it provides constructors and methods for the entire non-primitive vocabulary.

Build a local business with its name, email and contact point, then render it as a JSON-LD script. Nested entities remain live, so you can fill them out elsewhere before rendering.

The package includes graphs for multiple items, node identifiers, references, multi-typed entities and enumeration constants. Script output escapes HTML delimiters and CSP nonce attributes.

This is the Go port of [spatie/schema-org](https://github.com/spatie/schema-org). It is framework-independent and has no runtime dependencies. It follows the PHP package's permissive property behavior. It does not validate your structured data against Google's requirements.

Start with [installation and setup](installation-and-setup), then read [usage](usage).

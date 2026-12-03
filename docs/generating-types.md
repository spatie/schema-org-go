---
title: Generating types
weight: 7
---

The Python standard-library generator reads the [Schema.org 30.0 JSON-LD definitions](https://raw.githubusercontent.com/schemaorg/schemaorg/main/data/releases/30.0/schemaorg-all-https.jsonld), the same version pinned by the PHP package and Rust port. A copy is committed under `generator/`, so normal regeneration works offline with Python 3 and `gofmt`.

```sh
python3 generator/generate.py
```

This writes `vocabulary_generated.go` and `vocabulary_generated_test.go`. It generates 925 type constructors, 1,529 property setters, 536 enumeration constants and accessors on `Graph` and `MultiTypedEntity`. Every setter is available on every builder, including inherited and extension properties. Use `SetProperty` for properties outside the vocabulary.

Names are exported Go identifiers, such as `LocalBusiness`, `URL` and `ContentURL`. Enumeration constants include the parent type, such as `BookFormatTypeHardcover`. `ThreeDimensionalModel` is the Go constructor for `3DModel`. The JSON-LD output and string-based graph lookups keep the original name `3DModel`.

Primitive data types use Go values, not constructors. `TypeNames()` returns a copy of all generated names, and `IsType` tests membership. The generated API does not enforce Schema.org property ranges or validate Google's rich-result requirements.

To download the pinned upstream file again, run `python3 generator/generate.py --refresh`. To adopt a newer vocabulary, change the source URL and version in the generator, refresh, regenerate and review the diff. CI regenerates and rejects drift. Generated tests exercise each constructor, property mapping, enum URL and collection accessor.

The vocabulary and generator approach follow [spatie/schema-org](https://github.com/spatie/schema-org) at `5c67fb7b7fcbd0dfa0a7a5a4febe440f21d88c30` and [spatie/schema-org-rust](https://github.com/spatie/schema-org-rust) at `3e338ae0d5e329933081420803b7209ebd2b4a53`. Go tests also preserve the corrected `3DModel` wire name from the Rust port.

The vendored vocabulary is from Schema.org under the Apache 2.0 license, included at `generator/LICENSE-schemaorg`. The Go implementation is MIT licensed.

---
title: Generating types
weight: 7
---

The builder methods are generated from the [Schema.org 30.0 definitions](https://raw.githubusercontent.com/schemaorg/schemaorg/main/data/releases/30.0/schemaorg-all-https.jsonld). A copy is included in `generator/`. To regenerate the Go files, run:

```sh
python3 generator/generate.py
```

This writes `vocabulary_generated.go` and `vocabulary_generated_test.go`. You need Python 3 and `gofmt`.

Names are exported Go identifiers, such as `LocalBusiness`, `URL` and `ContentURL`. Enumeration constants include the parent type, such as `BookFormatTypeHardcover`. `ThreeDimensionalModel` is the Go constructor for `3DModel`. The JSON-LD output and string-based graph lookups keep the original name `3DModel`.

To download the pinned definitions again, run `python3 generator/generate.py --refresh`. To use a newer vocabulary, change the source URL and version in the generator, refresh and regenerate.

The vendored vocabulary is from Schema.org under the Apache 2.0 license, included at `generator/LICENSE-schemaorg`. The Go implementation is MIT licensed.

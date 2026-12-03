# Generate Schema.org structured data in Go

[![Latest version](https://img.shields.io/github/v/release/spatie/schema-org-go?style=flat-square)](https://github.com/spatie/schema-org-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/schema-org-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/schema-org-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/schema-org-go.svg)](https://pkg.go.dev/github.com/spatie/schema-org-go)

`schema-org-go` provides a fluent builder for Schema.org types and their properties. The generated API covers 925 types, 1,529 properties and 536 enumeration values from Schema.org 30.0. It has no runtime dependencies.

```go
package main

import (
    "fmt"
    schema "github.com/spatie/schema-org-go"
)

func main() {
    business := schema.LocalBusiness().
        Name("Spatie").
        Email("info@spatie.be").
        ContactPoint(schema.ContactPoint().AreaServed("Worldwide"))

    script, err := business.ToScript()
    if err != nil {
        panic(err)
    }
    fmt.Println(script)
}
```

## Support us

[<img src="https://spatie.be/github-ad-image/schema-org-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/schema-org-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer.

```sh
go get github.com/spatie/schema-org-go@v0.1.1
```

## Usage

All types can be instantiated through package functions such as `schema.LocalBusiness()`, or with `schema.New("LocalBusiness")`. Each returns a live `*schema.Entity`. Properties accept scalars, slices, string-keyed maps, nested documents, `time.Time`, `fmt.Stringer` and `json.Marshaler` values.

Use `SetProperty`, `GetProperty`, `GetProperties`, `HasProperty` and `RemoveProperty` for custom properties. `AddProperties` sets several properties at once. Nil and empty strings are ignored, while false, zero and empty collections are retained. `When` conditionally modifies a builder without breaking a chain.

`ToArray` returns a normalized `map[string]any`, `ToJSON` returns JSON bytes and `ToScript` renders a JSON-LD script tag. They return errors for invalid values. Entities, graphs and multi-typed entities also implement `json.Marshaler`. JSON object keys are sorted by Go's encoder, not by assignment order.

### Enumerations

Enumeration constants include their parent type, for example `schema.BookFormatTypeHardcover`. Assign one with `schema.Book().BookFormat(schema.BookFormatTypeHardcover)`.

### Identifier

`Identifier("#spatie")` renders as `@id`. A typed identifier such as `Identifier(schema.PropertyValue())` remains under `identifier`. `Referenced()` resolves the current identifier at render time without serializing the complete target, allowing circular links.

### Advanced usage

Use `schema.New("MyType").SetProperty("foo", "bar")` for an extension type. Embed `*schema.Entity` and implement `ToArray` to customize serialization. Collections and nested properties preserve your custom implementation. See [advanced usage](docs/advanced-usage.md) for an executable example.

### Graph - multiple items

```go
package main

import (
    "fmt"
    schema "github.com/spatie/schema-org-go"
)

func main() {
    graph := schema.NewGraph()
    graph.Product().Name("My cool Product").Brand(graph.Organization())
    graph.Hide("Organization")
    graph.Organization().Name("My awesome Company")

    script, err := graph.ToScript()
    if err != nil {
        panic(err)
    }
    fmt.Println(script)
}
```

Graph nodes can have a local key, such as `graph.Person("freekmurze")`. Keys default to `"default"` and do not become JSON-LD identifiers. `Add` rejects duplicates, `Set` replaces, and `Get` returns the original node, including custom implementations. `Hide` and `Show` affect one key, `HideAll` and `ShowAll` affect a whole type. Hidden helpers can still appear inside other nodes.

### Multi typed entities

`schema.NewMultiTypedEntity()` works like a graph with one component per type. For example, set `entity.HotelRoom().Name("Suite")` and `entity.Product().Offers(schema.Offer().Price(100))`. The output has one `@type` array and merged properties. Later components win property conflicts.

See the [documentation](https://spatie.be/docs/schema-org-go/v1/introduction) or [read the guides here](docs/introduction.md).

## Known issues

Builders are mutable and are not safe for concurrent modification. Use `Referenced()` for circular relationships. Cycles in serialized values and documents nested more than 1,000 levels return `ErrCycle`, including collections inside reference identifiers. Custom serializers own their validation and cycle handling.

This is a vocabulary builder, not a Schema.org validator. Property setters are available on every entity and accept `any`, matching PHP's permissive runtime behavior rather than enforcing its documented property ranges. Schema.org primitive data types use Go values rather than constructors. `ThreeDimensionalModel()` emits the wire type `3DModel`.

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Sebastian De Deyne](https://github.com/sebastiandedeyne)
- [Tom Witkowski](https://github.com/Gummibeer)
- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/schema-org-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.

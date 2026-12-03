# Generate Schema.org structured data in Go

[![Latest version](https://img.shields.io/github/v/release/spatie/schema-org-go?style=flat-square)](https://github.com/spatie/schema-org-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/schema-org-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/schema-org-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/schema-org-go.svg)](https://pkg.go.dev/github.com/spatie/schema-org-go)

`schema-org-go` provides a fluent builder for Schema.org types and their properties. The code is generated from Schema.org's JSON-LD standards file, so it provides constructors and methods for the entire non-primitive vocabulary.

```go
package examples

import schema "github.com/spatie/schema-org-go"

func render() (string, error) {
	return schema.LocalBusiness().
		Name("Spatie").
		Email("info@spatie.be").
		ContactPoint(schema.ContactPoint().AreaServed("Worldwide")).
		ToScript()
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

All types can be instantiated through package functions such as `schema.LocalBusiness()`, or with `schema.New("LocalBusiness")`.

All properties also accept slices of the expected data type. For example, `SameAs` accepts a string or a slice of strings.

Types can be converted to a map with `ToArray`, encoded as JSON with `ToJSON`, or rendered to a script with `ToScript`. These methods return an error. You can also use `json.Marshal`.

I recommend double checking your structured data with [Google's rich results test](https://search.google.com/test/rich-results).

### Enumerations

Enumeration constants include their parent type, for example `schema.BookFormatTypeHardcover`. Assign one with `schema.Book().BookFormat(schema.BookFormatTypeHardcover)`.

### Identifier

The `identifier` key is replaced by `@id` for simple string identifiers, following JSON-LD syntax.

### Advanced usage

If you need to set a custom property, use `SetProperty("foo", "bar")`. Retrieve it with `GetProperty("foo")`, or supply a default with `GetProperty("missing", "fallback")`.

Use `GetProperties` to retrieve all properties as a map, or `AddProperties` to set several at once. `GetContext` and `GetType` return the context and type. See [advanced usage](docs/advanced-usage.md) to customize serialization.

### Graph - multiple items

```go
package examples

import schema "github.com/spatie/schema-org-go"

func render() (string, error) {
	graph := schema.NewGraph()
	graph.Product().Name("My cool Product").Brand(graph.Organization())
	graph.Hide("Organization")
	graph.Organization().Name("My awesome Company")

	return graph.ToScript()
}
```

The graph is a collection of schemas that can link to each other and hide helper schemas from the script tag.

For multiple nodes of the same type, supply a local key such as `graph.Person("freekmurze")`. Without a key, `"default"` is used. See [graph node identifiers](docs/graphs.md#graph-node-identifiers).

### Multi typed entities

`schema.NewMultiTypedEntity()` works like a graph with one component per type. For example, set `entity.HotelRoom().Name("Suite")` and `entity.Product().Offers(schema.Offer().Price(100))`. The output has one `@type` array and merged properties. Later components win property conflicts.

See the [documentation](https://spatie.be/docs/schema-org-go/v1/introduction) or [read the guides here](docs/introduction.md).

## Known issues

The package builds structured data but does not validate it against Schema.org property ranges or Google's requirements. Schema.org primitive data types use Go values rather than constructors. Builders must not be modified concurrently.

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

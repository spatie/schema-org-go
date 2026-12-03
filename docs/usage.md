---
title: Usage
weight: 3
---

All types can be instantiated through package functions such as `schema.LocalBusiness()`, or with `schema.New("LocalBusiness")`.

```go
package examples

import schema "github.com/spatie/schema-org-go"

func render() (string, error) {
	business := schema.LocalBusiness().Name("Spatie").
		ContactPoint(schema.ContactPoint().AreaServed("Worldwide"))
	business.SameAs([]string{"https://spatie.be", "https://github.com/spatie"})
	business.When(true, func(entity *schema.Entity) {
		entity.Email("info@spatie.be")
	})

	return business.SetNonce("your-csp-nonce").ToScript()
}
```

All properties also accept slices of the expected data type. For example, `SameAs` accepts a string or a slice of strings.

Types can be converted to a normalized map with `ToArray`, encoded as JSON bytes with `ToJSON`, or rendered as a script with `ToScript`. Each returns an error, so encoding failures do not become empty or partial scripts. `json.Marshal(entity)` also works. Unlike PHP, there is no implicit string conversion to HTML.

For property access, use `HasProperty`, `GetProperty`, `SetProperty` and `RemoveProperty` instead of PHP's array notation.

I recommend double checking your structured data with [Google's rich results test](https://search.google.com/test/rich-results).

## Enumerations

All enumeration values are available as package constants prefixed with their type. For example, use `schema.Book().BookFormat(schema.BookFormatTypeHardcover)`.

## Identifier

The `identifier` key is replaced by `@id` for simple string identifiers, following JSON-LD syntax. A typed identifier remains under `identifier`.

Use `entity.Referenced()` to refer to another entity by its `@id` without including the complete entity.

Continue with [advanced usage](advanced-usage), [graphs](graphs) and [multi-typed entities](multi-typed-entities).

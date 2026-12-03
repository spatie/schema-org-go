---
title: Usage
weight: 3
---

```go
package main

import (
    "fmt"
    schema "github.com/spatie/schema-org-go"
)

func main() {
    business := schema.LocalBusiness().Name("Spatie").
        ContactPoint(schema.ContactPoint().AreaServed("Worldwide"))
    business.SameAs([]string{"https://spatie.be", "https://github.com/spatie"})
    business.When(true, func(entity *schema.Entity) {
        entity.Email("info@spatie.be")
    })

    script, err := business.SetNonce("your-csp-nonce").ToScript()
    if err != nil {
        panic(err)
    }
    fmt.Println(script)
}
```

All types can be instantiated through the package functions, such as `schema.LocalBusiness()`, or with `schema.New("LocalBusiness")`. Both return `*schema.Entity`. All properties accept slices of the expected data type. For example, `SameAs` accepts a string or a slice of strings.

Types can be converted to a normalized map with `ToArray`, encoded as JSON bytes with `ToJSON`, or rendered as a script with `ToScript`. Each returns an error, so encoding failures do not become empty or partial scripts. `json.Marshal(entity)` also works. Unlike PHP, there is no implicit string conversion to HTML.

JSON object keys are sorted by Go's encoder. Nested documents have their `@context` stripped. `time.Time` values render as ISO 8601 with seconds and a numeric timezone offset. `fmt.Stringer` and `json.Marshaler` values are supported. Other struct values, functions, channels and non-finite numbers return an error. String-keyed maps and slices are traversed recursively.

Nil and empty strings are ignored without overwriting a previous value. False, zero, empty slices and empty maps are retained. To remove a property, use `RemoveProperty` rather than assigning nil. PHP array-access operations correspond to `HasProperty`, `GetProperty`, `SetProperty` and `RemoveProperty`.

## Enumerations

All enumeration values are available as package constants prefixed with their type. For example, use `schema.Book().BookFormat(schema.BookFormatTypeHardcover)`.

## Identifier

The `identifier` key is replaced by `@id` for simple identifiers. A typed identifier remains under `identifier`. If both a simple `identifier` and `@id` are assigned, the simple identifier wins. Rendering does not mutate the original properties.

Use `entity.Referenced()` to include only the entity's current `@id`. Identifiers assigned later are resolved at render time. References retain their targets through Go's garbage collector, so circular reference links do not require manual lifetime management. A missing identifier renders as `{"@id":null}`. Calling `ToScript` on a reference renders its complete target, matching PHP.

References share the document's cycle and depth checks. Circular links through ordinary string identifiers are safe. An identifier collection that recursively includes its own reference, or exceeds the 1,000-level nesting limit, returns `ErrCycle` instead of recursing without a bound.

I recommend double checking your structured data with [Google's rich results test](https://search.google.com/test/rich-results).

Continue with [advanced usage](advanced-usage), [graphs](graphs) and [multi-typed entities](multi-typed-entities).

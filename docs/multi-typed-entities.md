---
title: Multi typed entities
weight: 6
---

Schema.org allows [multi typed entities](https://github.com/schemaorg/schemaorg/wiki/How-to-use-Multi-Typed-Entities-or-MTEs). Use `MultiTypedEntity`, which works similarly to the graph.

```go
package main

import (
    "fmt"
    schema "github.com/spatie/schema-org-go"
)

func main() {
    entity := schema.NewMultiTypedEntity()
    entity.HotelRoom().Name("The Presidential Suite")
    entity.Product().Offers(schema.Offer().
        Name("One Night").Price(100000).PriceCurrency("USD"))
    entity.Product().AggregateRating(schema.AggregateRating().
        BestRating(5).WorstRating(4))

    data, err := entity.ToJSON()
    if err != nil {
        panic(err)
    }
    fmt.Println(string(data))
}
```

The result is one object with `@type: ["HotelRoom", "Product"]`, the room's name, the product's offers and its aggregate rating. Components are live pointers.

Properties are merged in component insertion order. Later types win conflicts, so avoid defining the same property on different components unless that is what you want. Replacing an existing component with `Set` preserves its position.

`Add` rejects duplicate types with `ErrAlreadyExists`. `Set` inserts or replaces a type. `Has`, `Get`, `GetOrCreate` and `GetNodes` work like their graph counterparts without local keys. There is no visibility filter, because every component contributes to the single entity. `SetNonce` and `When` are available as well.

An empty multi-typed entity renders `{"@context":"https://schema.org","@type":[]}`. It can be nested inside another entity or rendered using `ToArray`, `ToJSON`, `json.Marshal` and `ToScript`.

---
title: Multi typed entities
weight: 6
---

Schema.org allows [multi typed entities](https://github.com/schemaorg/schemaorg/wiki/How-to-use-Multi-Typed-Entities-or-MTEs). Use `MultiTypedEntity`, which works similarly to the graph.

```go
package examples

import schema "github.com/spatie/schema-org-go"

func render() ([]byte, error) {
	entity := schema.NewMultiTypedEntity()
	entity.HotelRoom().Name("The Presidential Suite")
	entity.Product().Offers(schema.Offer().
		Name("One Night").Price(100000).PriceCurrency("USD"))
	entity.Product().AggregateRating(schema.AggregateRating().
		BestRating(5).WorstRating(4))

	return entity.ToJSON()
}
```

The result is one object with `@type: ["HotelRoom", "Product"]`, the room's name, the product's offers and its aggregate rating.

Properties are merged in component insertion order. Later types win conflicts, so avoid defining the same property on different types unless they hold the same value or the final value does not matter.

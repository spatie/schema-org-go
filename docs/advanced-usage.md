---
title: Advanced usage
weight: 4
---

If you need to set a custom property, use `SetProperty("foo", "bar")`. To retrieve a property, use `GetProperty("name")`. You can pass a fallback with `GetProperty("bar", "baz")`. An absent property without a fallback returns nil.

All properties can be retrieved as a map with `GetProperties`. Multiple properties can be set at once with `AddProperties(map[string]any{"name": "value", "foo": "bar"})`.

Context and type can be retrieved with `GetContext` and `GetType`. For custom types, use `schema.New("MyType")`. For custom serialization, embed `*schema.Entity` and implement `ToArray`.

```go
package examples

import schema "github.com/spatie/schema-org-go"

type Business struct {
	*schema.Entity
}

func (business *Business) ToArray() (map[string]any, error) {
	properties, err := business.Entity.ToArray()
	if err != nil {
		return nil, err
	}
	properties["custom"] = true
	return properties, nil
}

func render() ([]byte, error) {
	business := &Business{Entity: schema.LocalBusiness().Name("Spatie")}
	graph := schema.NewGraph().Set(business)
	graph.LocalBusiness().Email("info@spatie.be")

	return schema.ToJSON(graph)
}
```

To render the custom type directly, use `schema.ToJSON(business)` or `schema.ToScript(business, "nonce")`. Calling a method on the embedded `Entity` renders only that builder, not the custom `ToArray` implementation.

---
title: Advanced usage
weight: 4
---

If you need to set a custom property, use `SetProperty("foo", "bar")`. To retrieve a property, use `GetProperty("name")`. You can pass a fallback with `GetProperty("bar", "baz")`. An absent property without a fallback returns nil.

All explicitly assigned properties can be retrieved as a map with `GetProperties`. Multiple properties can be set at once with `AddProperties(map[string]any{"name": "value", "foo": "bar"})`. The returned map is a shallow copy, so changing its membership does not change the builder. Nested entities remain shared.

Context and type can be retrieved with `GetContext` and `GetType`. For custom types, use `schema.New("MyType")`. For custom serialization, embed `*schema.Entity` and implement `ToArray`.

```go
package main

import (
    "fmt"
    schema "github.com/spatie/schema-org-go"
)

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

func main() {
    business := &Business{Entity: schema.LocalBusiness().Name("Spatie")}
    graph := schema.NewGraph().Set(business)
    graph.LocalBusiness().Email("info@spatie.be")

    data, err := schema.ToJSON(graph)
    if err != nil {
        panic(err)
    }
    fmt.Println(string(data))
}
```

Collections retain the custom `schema.Type`, and generated accessors modify its embedded builder. `Get` and `GetOrCreate` return your original implementation. The same custom document can be assigned to a nested property. There are no process-wide factories or registries to override.

To render a custom type directly, call `schema.ToJSON(business)` or `schema.ToScript(business, "nonce")`. Calling a promoted method such as `business.Entity.ToJSON()` renders only the embedded builder, as usual with Go embedding. If you want `json.Marshal(business)` to use the override, implement `MarshalJSON` on the custom type by returning `schema.ToJSON(business)`.

Custom `ToArray` implementations must return serializable values and handle any cycles they introduce. Builders and collections are mutable. Do not modify them concurrently with rendering. Render to JSON bytes before sharing output between goroutines.

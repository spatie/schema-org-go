---
title: Graph - multiple items
weight: 5
---

The graph is a collection of schemas that can link to each other and prevent helper schemas from being rendered as top-level nodes in the script tag. Generated accessors get an already created or new instance of the requested type.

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

The organization remains accessible and appears inside the product even though it is hidden from `@graph`. Nested types remain live until rendering.

## Graph node identifiers

Sometimes you need to keep track of multiple nodes of the same type, for example several people in your organization. Supply a local key to any generated graph accessor.

```go
package main

import (
    "fmt"
    schema "github.com/spatie/schema-org-go"
)

func main() {
    graph := schema.NewGraph()
    graph.Person("freekmurze").GivenName("Freek").FamilyName("Van der Herten")
    graph.Person("sebastiandedeyne").GivenName("Sebastian").FamilyName("De Deyne")
    graph.Person("random").Name("Random Person")
    graph.Hide("Person", "random")

    data, err := graph.ToJSON()
    if err != nil {
        panic(err)
    }
    fmt.Println(string(data))
}
```

If you do not provide a key, the reserved key `"default"` is used. These local keys do not become JSON-LD `@id` values. Use `Identifier` on each entity when you need an identifier in the output.

`Add(node, key)` returns `ErrAlreadyExists` when occupied. `Set(node, key)` inserts or replaces without moving an existing node. `Get(typeName, key)` returns the original `schema.Type` or `ErrNotFound`. Use its `Builder()` method for generic fluent property access. `GetOrCreate(typeName, key)` accepts generated vocabulary names and returns `ErrInvalidType` for unknown names. For custom types, use `Add` or `Set`.

`Has` includes hidden nodes. `Remove` removes membership and reports whether the node existed. `GetNodes` returns a copy of membership with live node pointers. Nodes render grouped by type in first-insertion order, and by key insertion order within each type, matching PHP.

## Visibility and context

`Hide(typeName, key)` and `Show(typeName, key)` affect one key, defaulting to `"default"`. `HideAll(typeName)` and `ShowAll(typeName)` affect an entire type. Showing one key after hiding its type keeps the other existing nodes hidden. Nodes created afterward are shown, matching PHP's snapshot behavior. Showing a key before creating it also works.

Use `SetContext` to supply a custom string, context map or array. Nil restores the default `https://schema.org` context. `SetNonce` adds a CSP nonce to script output. `When(condition, func(*schema.Graph))` conditionally changes a graph.

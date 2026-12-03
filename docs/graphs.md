---
title: Graph - multiple items
weight: 5
---

The graph is a collection of schemas that can link to each other and prevent helper schemas from being rendered as top-level nodes in the script tag. Generated accessors get an already created or new instance of the requested type.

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

The organization remains accessible and appears inside the product even though it is hidden from `@graph`.

## Graph node identifiers

Sometimes you need to keep track of multiple nodes of the same type, for example several people in your organization. Supply a local key to any generated graph accessor.

```go
package examples

import schema "github.com/spatie/schema-org-go"

func render() ([]byte, error) {
	graph := schema.NewGraph()
	graph.Person("freekmurze").GivenName("Freek").FamilyName("Van der Herten")
	graph.Person("sebastiandedeyne").GivenName("Sebastian").FamilyName("De Deyne")
	graph.Person("random").Name("Random Person")
	graph.Hide("Person", "random")

	return graph.ToJSON()
}
```

If you do not provide a key, the reserved key `"default"` is used. These local keys do not become JSON-LD `@id` values. Use `Identifier` on each entity when you need an identifier in the output.

Use `Hide` and `Show` to change the visibility of one node, or `HideAll` and `ShowAll` for every node of a type.

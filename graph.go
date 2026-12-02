package schema

import (
	"errors"
	"fmt"
)

const IdentifierDefault = "default"

var (
	ErrAlreadyExists = errors.New("schema: type already in collection")
	ErrNotFound      = errors.New("schema: type not in collection")
	ErrInvalidType   = errors.New("schema: unknown vocabulary type")
)

// GraphNode pairs a live type with a local key, not a JSON-LD @id.
type GraphNode struct {
	Node       Type
	Identifier string
}

// Graph collects types and local keys in insertion order, grouped by type.
// Its zero value is ready to use. Hidden nodes remain accessible and linkable.
type Graph struct {
	nodes   []GraphNode
	hidden  map[string]map[string]bool
	context any
	nonce   string
}

func NewGraph() *Graph                         { return &Graph{} }
func (g *Graph) SetContext(context any) *Graph { g.context = context; return g }
func (g *Graph) GetContext() any {
	if g.context == nil {
		return Context
	}
	return g.context
}

func localKey(keys []string) string {
	if len(keys) == 0 {
		return IdentifierDefault
	}
	return keys[0]
}

func (g *Graph) index(typeName, key string) int {
	for i, item := range g.nodes {
		if item.Node.GetType() == typeName && item.Identifier == key {
			return i
		}
	}
	return -1
}

func (g *Graph) Has(typeName string, key ...string) bool {
	return g.index(typeName, localKey(key)) >= 0
}
func (g *Graph) Get(typeName string, key ...string) (Type, error) {
	i := g.index(typeName, localKey(key))
	if i < 0 {
		return nil, fmt.Errorf("%w: %s (%s)", ErrNotFound, typeName, localKey(key))
	}
	return g.nodes[i].Node, nil
}

func (g *Graph) Add(node Type, key ...string) error {
	if g.Has(node.GetType(), key...) {
		return fmt.Errorf("%w: %s (%s)", ErrAlreadyExists, node.GetType(), localKey(key))
	}
	g.Set(node, key...)
	return nil
}

func (g *Graph) Set(node Type, key ...string) *Graph {
	item := GraphNode{Node: node, Identifier: localKey(key)}
	if i := g.index(node.GetType(), item.Identifier); i >= 0 {
		g.nodes[i] = item
	} else {
		g.nodes = append(g.nodes, item)
	}
	return g
}

func (g *Graph) Remove(typeName string, key ...string) bool {
	i := g.index(typeName, localKey(key))
	if i < 0 {
		return false
	}
	g.nodes = append(g.nodes[:i], g.nodes[i+1:]...)
	return true
}

// GetOrCreate accepts vocabulary names. Use Set or Add for custom types.
func (g *Graph) GetOrCreate(typeName string, key ...string) (Type, error) {
	if !IsType(typeName) {
		return nil, fmt.Errorf("%w: %s", ErrInvalidType, typeName)
	}
	return g.ensure(typeName, key), nil
}

func (g *Graph) ensure(typeName string, key []string) Type {
	if node, err := g.Get(typeName, key...); err == nil {
		return node
	}
	node := New(typeName)
	g.Set(node, key...)
	return node
}

// Hide hides one key, defaulting to "default". Use HideAll for a whole type.
func (g *Graph) Hide(typeName string, key ...string) *Graph {
	if g.hidden == nil {
		g.hidden = make(map[string]map[string]bool)
	}
	if state, exists := g.hidden[typeName]; exists && state == nil {
		return g
	}
	if g.hidden[typeName] == nil {
		g.hidden[typeName] = make(map[string]bool)
	}
	g.hidden[typeName][localKey(key)] = true
	return g
}
func (g *Graph) HideAll(typeName string) *Graph {
	if g.hidden == nil {
		g.hidden = make(map[string]map[string]bool)
	}
	g.hidden[typeName] = nil
	return g
}

// Show after HideAll keeps other existing nodes hidden. Future nodes are shown,
// matching the PHP graph's snapshot behavior, including show-before-create.
func (g *Graph) Show(typeName string, key ...string) *Graph {
	if state, exists := g.hidden[typeName]; exists && state == nil {
		state = make(map[string]bool)
		for _, item := range g.nodes {
			if item.Node.GetType() == typeName {
				state[item.Identifier] = true
			}
		}
		g.hidden[typeName] = state
	}
	if state := g.hidden[typeName]; state != nil {
		delete(state, localKey(key))
	}
	return g
}
func (g *Graph) ShowAll(typeName string) *Graph { delete(g.hidden, typeName); return g }
func (g *Graph) GetNodes() []GraphNode          { return append([]GraphNode(nil), g.nodes...) }
func (g *Graph) When(condition bool, callback func(*Graph)) *Graph {
	if condition {
		callback(g)
	}
	return g
}
func (g *Graph) SetNonce(nonce string) *Graph     { g.nonce = nonce; return g }
func (g *Graph) ToArray() (map[string]any, error) { return newEncoder().document(g) }
func (g *Graph) MarshalJSON() ([]byte, error)     { return ToJSON(g) }
func (g *Graph) ToJSON() ([]byte, error)          { return ToJSON(g) }
func (g *Graph) ToScript() (string, error)        { return ToScript(g, g.nonce) }

func (g *Graph) render(s *encoder) (map[string]any, error) {
	nodes := make([]any, 0, len(g.nodes))
	seen := make(map[string]bool)
	for _, first := range g.nodes {
		typeName := first.Node.GetType()
		if seen[typeName] {
			continue
		}
		seen[typeName] = true
		for _, item := range g.nodes {
			if item.Node.GetType() != typeName {
				continue
			}
			if hidden, exists := g.hidden[typeName]; exists && (hidden == nil || hidden[item.Identifier]) {
				continue
			}
			value, err := s.value(item.Node)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, value)
		}
	}
	context, err := s.value(g.GetContext())
	return map[string]any{"@context": context, "@graph": nodes}, err
}

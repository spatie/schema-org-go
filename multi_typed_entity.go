package schema

// MultiTypedEntity describes one entity with multiple types. Later types win
// property conflicts. Its zero value is ready to use.
type MultiTypedEntity struct{ graph Graph }

func NewMultiTypedEntity() *MultiTypedEntity                  { return &MultiTypedEntity{} }
func (m *MultiTypedEntity) Add(node Type) error               { return m.graph.Add(node) }
func (m *MultiTypedEntity) Set(node Type) *MultiTypedEntity   { m.graph.Set(node); return m }
func (m *MultiTypedEntity) Has(typeName string) bool          { return m.graph.Has(typeName) }
func (m *MultiTypedEntity) Get(typeName string) (Type, error) { return m.graph.Get(typeName) }
func (m *MultiTypedEntity) GetOrCreate(typeName string) (Type, error) {
	return m.graph.GetOrCreate(typeName)
}
func (m *MultiTypedEntity) GetNodes() []Type {
	nodes := make([]Type, 0, len(m.graph.nodes))
	for _, item := range m.graph.nodes {
		nodes = append(nodes, item.Node)
	}
	return nodes
}
func (m *MultiTypedEntity) GetContext() string { return Context }
func (m *MultiTypedEntity) When(condition bool, callback func(*MultiTypedEntity)) *MultiTypedEntity {
	if condition {
		callback(m)
	}
	return m
}
func (m *MultiTypedEntity) SetNonce(nonce string) *MultiTypedEntity { m.graph.nonce = nonce; return m }
func (m *MultiTypedEntity) ToArray() (map[string]any, error)        { return newEncoder().document(m) }
func (m *MultiTypedEntity) MarshalJSON() ([]byte, error)            { return ToJSON(m) }
func (m *MultiTypedEntity) ToJSON() ([]byte, error)                 { return ToJSON(m) }
func (m *MultiTypedEntity) ToScript() (string, error)               { return ToScript(m, m.graph.nonce) }

func (m *MultiTypedEntity) render(s *encoder) (map[string]any, error) {
	result := make(map[string]any)
	types := make([]string, 0, len(m.graph.nodes))
	for _, node := range m.GetNodes() {
		value, err := s.document(node)
		if err != nil {
			return nil, err
		}
		types = append(types, node.GetType())
		for key, property := range value {
			if key != "@context" && key != "@type" {
				result[key] = property
			}
		}
	}
	result["@context"] = Context
	result["@type"] = types
	return result, nil
}

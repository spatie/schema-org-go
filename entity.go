// Package schema builds Schema.org JSON-LD documents and safe script tags.
// Builders are mutable and must not be modified concurrently with rendering.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"reflect"
	"time"
)

const Context = "https://schema.org"

// Document is implemented by entities, graphs and custom JSON-LD documents.
type Document interface {
	ToArray() (map[string]any, error)
}

// Type is a graph component. Embed *Entity to customize serialization while
// retaining the generated fluent builder and collection accessors.
type Type interface {
	Document
	GetType() string
	Builder() *Entity
}

var ErrCycle = errors.New("schema: cyclic or excessively nested document, use Referenced for links")

// Entity is a live fluent builder. Nested entities retain their pointers, so
// later changes are visible when the document is rendered.
type Entity struct {
	typeName   string
	properties map[string]any
	nonce      string
}

// New creates a builder for any vocabulary or custom type.
func New(typeName string) *Entity {
	return &Entity{typeName: typeName, properties: make(map[string]any)}
}

func (e *Entity) GetType() string    { return e.typeName }
func (e *Entity) GetContext() string { return Context }
func (e *Entity) Builder() *Entity   { return e }

// SetProperty ignores nil and empty strings without deleting existing values.
func (e *Entity) SetProperty(name string, value any) *Entity {
	if value == nil {
		return e
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		if v.Len() == 0 {
			return e
		}
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Interface, reflect.Func, reflect.Chan:
		if v.IsNil() {
			return e
		}
	}
	if e.properties == nil {
		e.properties = make(map[string]any)
	}
	e.properties[name] = value
	return e
}

func (e *Entity) AddProperties(properties map[string]any) *Entity {
	for name, value := range properties {
		e.SetProperty(name, value)
	}
	return e
}

// GetProperty returns the assigned value, or fallback when absent.
func (e *Entity) GetProperty(name string, fallback ...any) any {
	if value, ok := e.properties[name]; ok {
		return value
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return nil
}

// GetProperties copies the property map, retaining live values.
func (e *Entity) GetProperties() map[string]any {
	result := make(map[string]any, len(e.properties))
	for name, value := range e.properties {
		result[name] = value
	}
	return result
}

func (e *Entity) HasProperty(name string) bool       { _, ok := e.properties[name]; return ok }
func (e *Entity) RemoveProperty(name string) *Entity { delete(e.properties, name); return e }
func (e *Entity) When(condition bool, callback func(*Entity)) *Entity {
	if condition {
		callback(e)
	}
	return e
}
func (e *Entity) SetNonce(nonce string) *Entity { e.nonce = nonce; return e }

func (e *Entity) ToArray() (map[string]any, error) { return newEncoder().document(e) }
func (e *Entity) MarshalJSON() ([]byte, error)     { return ToJSON(e) }
func (e *Entity) ToJSON() ([]byte, error)          { return ToJSON(e) }
func (e *Entity) ToScript() (string, error)        { return ToScript(e, e.nonce) }

// Reference resolves an entity's current identifier at render time.
type Reference struct{ target *Entity }

func (e *Entity) Referenced() *Reference { return &Reference{target: e} }
func (r *Reference) ToArray() (map[string]any, error) {
	return newEncoder().document(r)
}

func (r *Reference) render(s *encoder) (map[string]any, error) {
	id := r.target.GetProperty("identifier")
	if _, typed := id.(Document); id == nil || typed {
		id = r.target.GetProperty("@id")
	}
	if _, typed := id.(Document); typed {
		id = nil
	}
	value, err := s.value(id)
	return map[string]any{"@id": value}, err
}
func (r *Reference) MarshalJSON() ([]byte, error) { return ToJSON(r) }

// ToScript renders the complete target, matching PHP's reference behavior.
func (r *Reference) ToScript() (string, error) { return r.target.ToScript() }

// ToJSON encodes a document using Go's HTML-safe JSON encoding.
func ToJSON(document Document) ([]byte, error) {
	value, err := document.ToArray()
	if err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

// ToScript escapes JSON HTML delimiters and the optional CSP nonce attribute.
// It never returns partial HTML when encoding fails.
func ToScript(document Document, nonce string) (string, error) {
	data, err := ToJSON(document)
	if err != nil {
		return "", err
	}
	attr := ""
	if nonce != "" {
		attr = ` nonce="` + html.EscapeString(nonce) + `"`
	}
	return `<script type="application/ld+json"` + attr + `>` + string(data) + `</script>`, nil
}

type encoder struct {
	active map[Document]bool
	depth  int
}

func newEncoder() *encoder { return &encoder{active: make(map[Document]bool)} }

func (s *encoder) document(document Document) (map[string]any, error) {
	// Only built-in pointer documents are tracked here. Custom documents own
	// their ToArray implementation and can contain non-comparable values.
	switch document.(type) {
	case *Entity, *Graph, *MultiTypedEntity, *Reference:
		if s.active[document] {
			return nil, ErrCycle
		}
		s.active[document] = true
		defer delete(s.active, document)
	}
	switch node := document.(type) {
	case *Entity:
		result := map[string]any{"@context": Context, "@type": node.GetType()}
		for name, value := range node.properties {
			if name == "@context" || name == "@type" {
				continue
			}
			if name == "identifier" {
				if _, typed := value.(Document); !typed {
					name = "@id"
				}
			}
			// A simple identifier takes precedence over an explicit @id.
			if name == "@id" && node.HasProperty("identifier") {
				if _, typed := node.GetProperty("identifier").(Document); !typed {
					value = node.GetProperty("identifier")
				}
			}
			serialized, err := s.value(value)
			if err != nil {
				return nil, fmt.Errorf("schema: property %q: %w", name, err)
			}
			result[name] = serialized
		}
		return result, nil
	case *Graph:
		return node.render(s)
	case *MultiTypedEntity:
		return node.render(s)
	case *Reference:
		return node.render(s)
	default:
		return document.ToArray()
	}
}

func (s *encoder) value(value any) (any, error) {
	s.depth++
	defer func() { s.depth-- }()
	if s.depth > 1000 {
		return nil, ErrCycle
	}
	if value == nil {
		return nil, nil
	}
	v := reflect.ValueOf(value)
	if (v.Kind() == reflect.Pointer || v.Kind() == reflect.Slice || v.Kind() == reflect.Map) && v.IsNil() {
		return nil, nil
	}
	switch value := value.(type) {
	case Document:
		result, err := s.document(value)
		if err != nil {
			return nil, err
		}
		nested := make(map[string]any, len(result))
		for key, property := range result {
			if key != "@context" {
				nested[key] = property
			}
		}
		return nested, nil
	case time.Time:
		return value.Format("2006-01-02T15:04:05-07:00"), nil
	case *time.Time:
		return value.Format("2006-01-02T15:04:05-07:00"), nil
	case json.Number:
		_, err := json.Marshal(value)
		return value, err
	case json.Marshaler:
		data, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		var result any
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		err = decoder.Decode(&result)
		return result, err
	case fmt.Stringer:
		return value.String(), nil
	}
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		result := make([]any, v.Len())
		for i := range result {
			item, err := s.value(v.Index(i).Interface())
			if err != nil {
				return nil, err
			}
			result[i] = item
		}
		return result, nil
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("schema: map keys must be strings")
		}
		result := make(map[string]any, v.Len())
		iter := v.MapRange()
		for iter.Next() {
			item, err := s.value(iter.Value().Interface())
			if err != nil {
				return nil, err
			}
			result[iter.Key().String()] = item
		}
		return result, nil
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		if _, err := json.Marshal(value); err != nil {
			return nil, err
		}
		return value, nil
	default:
		return nil, fmt.Errorf("schema: unsupported property type %T", value)
	}
}

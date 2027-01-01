package specification

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
)

// SchemaID is one-based and local to a Document. Nodes[id-1] owns the data.
type SchemaID int

// Schema is a use of a schema. Nil means absent, empty Ref means inline.
type Schema struct {
	ID  SchemaID
	Ref string
}

type SchemaGraph struct {
	Components []NamedSchema
	Nodes      []SchemaNode
}

type NamedSchema struct {
	Name   string
	Schema Schema
}

// JSONValue is immutable JSON text. The empty Go string means absent,
// while explicit null and the empty JSON string are "null" and `""`.
type JSONValue string

// Decimal holds a JSON number spelling. Empty means absent. Keeping text
// avoids both float rounding and json.Number's empty-to-zero encoding.
type Decimal string

type SchemaNode struct {
	ID                                        SchemaID
	Title, Description                        string
	Type, Format, Pattern                     *string
	Nullable, ReadOnly, WriteOnly, Deprecated *bool
	Default, Example                          JSONValue
	Enum                                      []JSONValue

	Minimum, Maximum, MultipleOf       Decimal
	ExclusiveMinimum, ExclusiveMaximum *bool
	MinLength, MaxLength               *uint64

	Properties                   []NamedSchema
	Required                     []string
	MinProperties, MaxProperties *uint64
	AdditionalProperties         AdditionalProperties

	Items              *Schema
	MinItems, MaxItems *uint64
	UniqueItems        *bool

	AllOf, AnyOf, OneOf []Schema
	Not                 *Schema
	Discriminator       *Discriminator
}

// Both fields are nil when the keyword was omitted.
type AdditionalProperties struct {
	Allowed *bool
	Schema  *Schema
}

type Discriminator struct {
	PropertyName string
	Mapping      []DiscriminatorMapping
}

type DiscriminatorMapping struct{ Value, Destination string }

// Read presence and numbers from the checked source. The typed model
// collapses some zero values and stores numeric bounds as float64.
func nodeFields(raw map[string]any, s *openapi3.Schema) (SchemaNode, error) {
	// Typed decoding can collapse invalid declarations into absent links.
	// Check presence before the graph loses that distinction.
	for _, key := range []string{"not", "items", "properties", "additionalProperties", "title", "description"} {
		if value, present := raw[key]; present && value == nil {
			return SchemaNode{}, ErrInvalid
		}
	}
	for _, key := range []string{"allOf", "anyOf", "oneOf", "required"} {
		if value, present := raw[key]; present {
			group, ok := value.([]any)
			if !ok || len(group) == 0 {
				return SchemaNode{}, ErrInvalid
			}
		}
	}
	if value, present := raw["discriminator"]; present {
		d, _ := value.(map[string]any)
		if _, ok := d["propertyName"].(string); !ok {
			return SchemaNode{}, ErrInvalid
		}
		if mapping, exists := d["mapping"]; exists && mapping == nil {
			return SchemaNode{}, ErrInvalid
		}
	}
	node := SchemaNode{Title: s.Title, Description: s.Description}
	for key, dst := range map[string]**string{"type": &node.Type, "format": &node.Format, "pattern": &node.Pattern} {
		if v, exists := raw[key]; exists {
			str, ok := v.(string)
			if !ok {
				return SchemaNode{}, ErrInvalid
			}
			*dst = &str
		}
	}
	for key, dst := range map[string]**bool{
		"nullable": &node.Nullable, "readOnly": &node.ReadOnly, "writeOnly": &node.WriteOnly, "deprecated": &node.Deprecated,
		"exclusiveMinimum": &node.ExclusiveMinimum, "exclusiveMaximum": &node.ExclusiveMaximum, "uniqueItems": &node.UniqueItems,
	} {
		if v, exists := raw[key]; exists {
			flag, ok := v.(bool)
			if !ok {
				return SchemaNode{}, ErrInvalid
			}
			*dst = &flag
		}
	}
	for key, dst := range map[string]*Decimal{"minimum": &node.Minimum, "maximum": &node.Maximum, "multipleOf": &node.MultipleOf} {
		if v, exists := raw[key]; exists {
			number, ok := v.(json.Number)
			if !ok {
				return SchemaNode{}, ErrInvalid
			}
			*dst = Decimal(number)
		}
	}
	for key, dst := range map[string]**uint64{
		"minLength": &node.MinLength, "maxLength": &node.MaxLength, "minItems": &node.MinItems,
		"maxItems": &node.MaxItems, "minProperties": &node.MinProperties, "maxProperties": &node.MaxProperties,
	} {
		if v, exists := raw[key]; exists {
			number, ok := v.(json.Number)
			if !ok {
				return SchemaNode{}, ErrInvalid
			}
			count, err := strconv.ParseUint(number.String(), 10, 64)
			if err != nil {
				return SchemaNode{}, ErrInvalid
			}
			*dst = &count
		}
	}
	if allowed, ok := raw["additionalProperties"].(bool); ok {
		node.AdditionalProperties.Allowed = &allowed
	}
	return node, nil
}

func (n *normalizer) annotations(ctx context.Context, node *SchemaNode, raw map[string]any, s *openapi3.Schema) error {
	for _, key := range []string{"default", "example"} {
		if value, exists := raw[key]; exists {
			text, err := n.jsonValue(ctx, value)
			if err != nil {
				return err
			}
			if key == "default" {
				node.Default = text
			} else {
				node.Example = text
			}
		}
	}
	if values, exists := raw["enum"]; exists {
		list, ok := values.([]any)
		if !ok {
			return ErrInvalid
		}
		node.Enum = make([]JSONValue, 0, len(list))
		for _, value := range list {
			text, err := n.jsonValue(ctx, value)
			if err != nil {
				return err
			}
			node.Enum = append(node.Enum, text)
		}
	}
	// Typed []string decoding turns null into a valid empty property name.
	required, _ := raw["required"].([]any)
	for _, value := range required {
		name, ok := value.(string)
		if !ok {
			return ErrInvalid
		}
		if err := n.charge(ctx, name); err != nil {
			return err
		}
		node.Required = append(node.Required, name)
	}
	slices.Sort(node.Required)
	if d := s.Discriminator; d != nil {
		if err := n.charge(ctx, d.PropertyName); err != nil {
			return err
		}
		node.Discriminator = &Discriminator{PropertyName: d.PropertyName}
		for _, key := range slices.Sorted(maps.Keys(d.Mapping)) {
			dest := d.Mapping[key].Ref
			// The typed decoder also represents a JSON null destination as "".
			if dest == "" {
				return ErrInvalid
			}
			if err := n.charge(ctx, key, dest); err != nil {
				return err
			}
			node.Discriminator.Mapping = append(node.Discriminator.Mapping, DiscriminatorMapping{Value: key, Destination: dest})
		}
	}
	return nil
}

func (n *normalizer) jsonValue(ctx context.Context, v any) (JSONValue, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if text, ok := v.(string); ok && len(text) > maxValueBytes-n.valueBytes {
		return "", ErrLimit
	}
	data, err := json.Marshal(v)
	if err != nil {
		return "", ErrInvalid
	}
	n.valueBytes += len(data)
	if n.valueBytes > maxValueBytes {
		return "", ErrLimit
	}
	text := JSONValue(data)
	return text, n.charge(ctx, string(text))
}

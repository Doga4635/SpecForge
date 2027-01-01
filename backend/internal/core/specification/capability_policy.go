package specification

import (
	"context"
	"strconv"
)

type findings []Finding

func (f *findings) add(feature Feature, reason Reason, message string, generation, validation Support) {
	*f = append(*f, Finding{feature, reason, message, Capability{generation, validation}})
}

func enabled(flag *bool) bool { return flag != nil && *flag }

// Emit a fixed sequence of local findings. The graph pass handles children.
// Never interpolate metadata, inspect arbitrary JSON or compile patterns.
func policy(ctx context.Context, n SchemaNode, recursive, shared bool) (findings, error) {
	var f findings
	typ := ""
	if n.Type != nil {
		typ = *n.Type
	}
	switch typ {
	case "string", "integer", "number", "boolean", "object", "array":
		f.add("type", "known_type", "The declared type is in scope.", Supported, Supported)
	default:
		f.add("type", "unclear_type", "A recognized local type is required.", Unknown, Unknown)
	}
	if n.Type != nil && enabled(n.Nullable) {
		f.add("nullable", "conditional_null", "Null needs a local type and compatible constraints.", Limited, Limited)
	}
	if n.Enum != nil {
		if len(n.Enum) == 0 {
			f.add("enum", "empty_enum", "No enum member is available.", Unknown, Unknown)
		} else {
			f.add("enum", "enum_selection", "Candidates need compatible members and exact comparison.", Limited, Limited)
		}
	}
	if n.Default != "" {
		f.add("default", "default_hint", "A default needs checking before use and imposes no assertion.", Limited, Supported)
	}
	if n.Example != "" {
		f.add("example", "example_hint", "An example needs checking before use and imposes no assertion.", Limited, Supported)
	}
	if enabled(n.ReadOnly) {
		f.add("readOnly", "omit_request", "Request omission depends on property context.", Limited, Supported)
	}
	if enabled(n.WriteOnly) {
		f.add("writeOnly", "omit_response", "Response omission depends on property context.", Supported, Limited)
	}
	f.scalar(n, typ)
	if err := f.container(ctx, n, typ); err != nil {
		return nil, err
	}
	for _, rule := range []struct {
		feature Feature
		present bool
	}{
		{"allOf", n.AllOf != nil}, {"anyOf", n.AnyOf != nil}, {"oneOf", n.OneOf != nil}, {"not", n.Not != nil}, {"discriminator", n.Discriminator != nil},
	} {
		if rule.present {
			f.add(rule.feature, "composition_outside_scope", "Composition and dispatch are outside the MVP.", Unsupported, Unsupported)
		}
	}
	if shared {
		f.add("reference", "shared_target", "Multiple links reuse one definition.", Supported, Supported)
	}
	if recursive {
		f.add("reference", "recursive_target", "Generation needs a stopping rule and validation needs bounded descent.", Unsupported, Limited)
	}
	return f, nil
}

func integerBound(value Decimal) bool {
	if len(value) > len("-9223372036854775808") {
		return false
	}
	_, err := strconv.ParseInt(string(value), 10, 64)
	return err == nil
}

func (f *findings) scalar(n SchemaNode, typ string) {
	for _, bound := range []struct {
		feature   Feature
		value     Decimal
		exclusive *bool
	}{
		{"minimum", n.Minimum, n.ExclusiveMinimum}, {"maximum", n.Maximum, n.ExclusiveMaximum},
	} {
		if bound.value == "" {
			if enabled(bound.exclusive) {
				f.add(bound.feature, "missing_bound", "An exclusive flag lacks its bound.", Unknown, Unknown)
			}
			continue
		}
		// Parse only the small integral subset. No rounding or exponent expansion.
		if typ == "integer" && integerBound(bound.value) {
			f.add(bound.feature, "integer_bound", "A signed 64-bit integer bound is in scope.", Supported, Supported)
		} else {
			f.add(bound.feature, "exact_arithmetic", "Precision and candidate steps require exact arithmetic.", Limited, Limited)
		}
		if enabled(bound.exclusive) {
			f.add(bound.feature, "exclusive_bound", "The boundary itself must be excluded.", Supported, Supported)
		}
	}
	if n.MultipleOf != "" {
		f.add("multipleOf", "multiple_outside_scope", "Exact multiple checks are outside the MVP.", Unsupported, Unsupported)
	}
	if n.MinLength != nil || n.MaxLength != nil {
		f.add("length", "unicode_length", "Generation needs a size budget. Count Unicode code points.", Limited, Supported)
	}
	if n.Pattern != nil {
		f.add("pattern", "pattern_outside_scope", "Pattern execution is outside the MVP.", Unsupported, Unsupported)
	}
	if n.Format != nil {
		switch {
		case typ == "string" && (*n.Format == "date" || *n.Format == "date-time" || *n.Format == "uuid"):
			f.add("format", "known_format", "Fixed samples need constraint checks and assertions need an explicit policy.", Limited, Limited)
		default:
			f.add("format", "unknown_format", "No format policy applies to this type and format.", Unknown, Unknown)
		}
	}
	if (typ != "integer" && typ != "number" && (n.Minimum != "" || n.Maximum != "" || n.MultipleOf != "")) ||
		(typ != "string" && (n.Pattern != nil || n.MinLength != nil || n.MaxLength != nil)) {
		f.add("type", "scalar_mismatch", "Scalar constraints lack a matching local type.", Unknown, Unknown)
	}
}

func (f *findings) container(ctx context.Context, n SchemaNode, typ string) error {
	if len(n.Properties) > 0 {
		f.add("properties", "named_properties", "Named properties permit required and optional variants.", Supported, Supported)
	}
	if len(n.Required) > 0 {
		names := make(map[string]bool, len(n.Properties))
		for _, p := range n.Properties {
			if err := ctx.Err(); err != nil {
				return err
			}
			names[p.Name] = true
		}
		complete := true
		for _, name := range n.Required {
			if err := ctx.Err(); err != nil {
				return err
			}
			if !names[name] {
				complete = false
				break
			}
		}
		if complete {
			f.add("required", "required_names", "Required names have declared properties.", Supported, Supported)
		} else {
			f.add("required", "undeclared_required", "A required name lacks a declared schema. Presence can still be checked.", Unknown, Supported)
		}
	}
	if n.MinProperties != nil || n.MaxProperties != nil {
		f.add("propertyCount", "property_count", "Generation depends on available names and size limits.", Limited, Supported)
	}
	if n.AdditionalProperties.Schema != nil {
		f.add("additionalProperties", "schema_map", "Schema-valued maps are outside the MVP.", Unsupported, Unsupported)
	} else if n.AdditionalProperties.Allowed != nil {
		f.add("additionalProperties", "boolean_map", "Allowing or forbidding extra names is in scope.", Supported, Supported)
	}
	if n.Items != nil {
		f.add("items", "item_schema", "A single item schema is in scope.", Supported, Supported)
	} else if typ == "array" {
		f.add("items", "missing_items", "No item schema is available.", Unknown, Unknown)
	}
	if n.MinItems != nil || n.MaxItems != nil {
		f.add("itemCount", "item_count", "Generation needs a bounded collection size.", Limited, Supported)
	}
	if enabled(n.UniqueItems) {
		f.add("uniqueItems", "uniqueness_outside_scope", "Deep uniqueness checks are outside the MVP.", Unsupported, Unsupported)
	}
	if (typ != "object" && (len(n.Properties) > 0 || len(n.Required) > 0 || n.MinProperties != nil || n.MaxProperties != nil || n.AdditionalProperties != (AdditionalProperties{}))) ||
		(typ != "array" && (n.Items != nil || n.MinItems != nil || n.MaxItems != nil || enabled(n.UniqueItems))) {
		f.add("type", "container_mismatch", "Container constraints lack a matching local type.", Unknown, Unknown)
	}
	return nil
}

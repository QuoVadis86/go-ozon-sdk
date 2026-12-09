package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"time"
)

func addRequestConstraints(schema map[string]interface{}, op operationDoc) {
	if len(op.RequestRequired) != 0 {
		schema["required"] = op.RequestRequired
	}
	if len(op.RequestOneOf) != 0 {
		choices := make([]map[string]interface{}, 0, len(op.RequestOneOf))
		for _, required := range op.RequestOneOf {
			choices = append(choices, map[string]interface{}{"required": required})
		}
		schema["oneOf"] = choices
	}
	properties, _ := schema["properties"].(map[string]interface{})
	for name, limits := range op.RequestLimits {
		field, ok := properties[name].(map[string]interface{})
		if !ok {
			continue
		}
		if limits.Minimum != nil {
			field["minimum"] = *limits.Minimum
		}
		if limits.Maximum != nil {
			field["maximum"] = *limits.Maximum
		}
		if limits.MinItems != nil {
			field["minItems"] = *limits.MinItems
		}
		if limits.MaxItems != nil {
			field["maxItems"] = *limits.MaxItems
		}
	}
	for path, required := range op.NestedRequired {
		if nested := nestedSchema(schema, path); nested != nil {
			nested["required"] = required
		}
	}
}

func nestedSchema(root map[string]interface{}, path string) map[string]interface{} {
	current := root
	defs, _ := root["$defs"].(map[string]map[string]interface{})
	for _, part := range strings.Split(path, ".") {
		properties, _ := current["properties"].(map[string]interface{})
		node, _ := properties[strings.TrimSuffix(part, "[]")].(map[string]interface{})
		if node == nil {
			return nil
		}
		if strings.HasSuffix(part, "[]") {
			node, _ = node["items"].(map[string]interface{})
			if node == nil {
				return nil
			}
		}
		if ref, _ := node["$ref"].(string); ref != "" {
			name := strings.TrimPrefix(ref, "#/$defs/")
			node = defs[name]
		}
		if node == nil {
			return nil
		}
		current = node
	}
	return current
}

type schemaBuilder struct {
	defs map[string]map[string]interface{}
}

func schemaDocument(t reflect.Type) map[string]interface{} {
	b := schemaBuilder{defs: make(map[string]map[string]interface{})}
	root := b.schema(t)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() == reflect.Struct && t.Name() != "" && t != reflect.TypeOf(time.Time{}) {
		root = b.defs[t.String()]
	}
	rootCopy := make(map[string]interface{}, len(root)+2)
	for key, value := range root {
		rootCopy[key] = value
	}
	root = rootCopy
	root["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	if len(b.defs) != 0 {
		root["$defs"] = b.defs
	}
	return root
}

func (b *schemaBuilder) schema(t reflect.Type) map[string]interface{} {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == reflect.TypeOf(time.Time{}) {
		return map[string]interface{}{"type": "string", "format": "date-time"}
	}
	if t == reflect.TypeOf(json.RawMessage{}) {
		return map[string]interface{}{}
	}
	if t.Kind() == reflect.Struct && t.Name() != "" {
		name := t.String()
		if _, seen := b.defs[name]; seen {
			return map[string]interface{}{"$ref": "#/$defs/" + strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")}
		}
		b.defs[name] = nil // Reserve before visiting fields to handle recursive types.
		definition := b.objectSchema(t)
		if description := docs.Types[name]; description != "" {
			definition["description"] = description
		}
		b.defs[name] = definition
		return map[string]interface{}{"$ref": "#/$defs/" + strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")}
	}
	switch t.Kind() {
	case reflect.Struct:
		return b.objectSchema(t)
	case reflect.Slice, reflect.Array:
		if t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8 {
			return map[string]interface{}{"type": "string", "contentEncoding": "base64"}
		}
		return map[string]interface{}{"type": "array", "items": b.schema(t.Elem())}
	case reflect.Map:
		if t.Key().Kind() == reflect.String {
			return map[string]interface{}{"type": "object", "additionalProperties": b.schema(t.Elem())}
		}
	case reflect.Bool:
		return map[string]interface{}{"type": "boolean"}
	case reflect.String:
		result := map[string]interface{}{"type": "string"}
		if values := docs.Enums[t.String()]; len(values) != 0 {
			result["enum"] = values
		}
		if description := docs.Types[t.String()]; description != "" {
			result["description"] = description
		}
		return result
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]interface{}{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]interface{}{"type": "number"}
	}
	return map[string]interface{}{}
}

func (b *schemaBuilder) objectSchema(t reflect.Type) map[string]interface{} {
	properties := make(map[string]interface{})
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.PkgPath != "" {
			continue
		}
		parts := strings.Split(field.Tag.Get("json"), ",")
		name := parts[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		fieldSchema := b.schema(field.Type)
		for _, option := range parts[1:] {
			if option == "string" {
				fieldSchema = map[string]interface{}{"type": "string"}
			}
		}
		if description := docs.Fields[t.String()][name]; description != "" {
			fieldSchema["description"] = description
		}
		properties[name] = fieldSchema
	}
	return map[string]interface{}{"type": "object", "properties": properties}
}

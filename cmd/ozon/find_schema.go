package main

import (
	"sort"
	"strings"
	"unicode/utf8"
)

type fieldHint struct {
	Path        string `json:"path"`
	Type        string `json:"type"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
}

func requestFieldHints(schema map[string]interface{}, op operationDoc) []fieldHint {
	properties, _ := schema["properties"].(map[string]interface{})
	var names []string
	for name := range properties {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		iRequired, jRequired := containsString(op.RequestRequired, names[i]), containsString(op.RequestRequired, names[j])
		if iRequired != jRequired {
			return iRequired
		}
		return names[i] < names[j]
	})
	if len(names) > 12 {
		names = names[:12]
	}
	result := make([]fieldHint, 0, len(names)+len(op.NestedRequired)*2)
	for _, name := range names {
		result = append(result, hintForPath(schema, name, containsString(op.RequestRequired, name)))
	}
	var nested []string
	for parent, required := range op.NestedRequired {
		for _, name := range required {
			nested = append(nested, parent+"."+name)
		}
	}
	sort.Strings(nested)
	for _, path := range nested {
		if len(result) >= 20 {
			break
		}
		result = append(result, hintForPath(schema, path, true))
	}
	return result
}

func hintForPath(schema map[string]interface{}, path string, required bool) fieldHint {
	node := nestedSchema(schema, path)
	hint := fieldHint{Path: path, Type: "unknown", Required: required}
	if node == nil {
		return hint
	}
	if kind, ok := node["type"].(string); ok {
		hint.Type = kind
	}
	if description, ok := node["description"].(string); ok {
		hint.Description = firstSummary(description)
	}
	return hint
}

func containsString(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func responsePathPreview(schema map[string]interface{}) []string {
	defs, _ := schema["$defs"].(map[string]map[string]interface{})
	var paths []string
	var visit func(map[string]interface{}, string, int)
	visit = func(node map[string]interface{}, path string, depth int) {
		if len(paths) >= 12 {
			return
		}
		if ref, _ := node["$ref"].(string); ref != "" {
			node = defs[strings.TrimPrefix(ref, "#/$defs/")]
			if node == nil {
				return
			}
		}
		if node["type"] == "array" {
			path += "[]"
			child, _ := node["items"].(map[string]interface{})
			if child != nil && depth < 2 {
				visit(child, path, depth+1)
				return
			}
		}
		properties, _ := node["properties"].(map[string]interface{})
		if len(properties) == 0 || depth >= 2 {
			if path != "" {
				paths = append(paths, path)
			}
			return
		}
		var names []string
		for name := range properties {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			child, _ := properties[name].(map[string]interface{})
			if child == nil {
				continue
			}
			childPath := name
			if path != "" {
				childPath = path + "." + name
			}
			visit(child, childPath, depth+1)
			if len(paths) >= 12 {
				return
			}
		}
	}
	visit(schema, "", 0)
	return paths
}

func firstSummary(description string) string {
	summary := strings.TrimSpace(strings.Split(description, "\n")[0])
	if utf8.RuneCountInString(summary) > 120 {
		return string([]rune(summary)[:120]) + "…"
	}
	return summary
}

func rootSchemaFields(schema map[string]interface{}) []string {
	properties, _ := schema["properties"].(map[string]interface{})
	fields := make([]string, 0, len(properties))
	for name := range properties {
		fields = append(fields, name)
	}
	sort.Strings(fields)
	if len(fields) > 20 {
		fields = fields[:20]
	}
	return fields
}

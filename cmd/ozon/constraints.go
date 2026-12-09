package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// validateSwaggerRequest is used only for dry runs. The bundled Swagger has
// known gaps, so its constraints must not prevent a real API call.
func validateSwaggerRequest(body []byte, op operationDoc) error {
	if op.Path == "" {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return err
	}
	for _, name := range op.RequestRequired {
		if _, present := fields[name]; !present {
			return fmt.Errorf("request is missing required field %q (from bundled Swagger)", name)
		}
	}
	if len(op.NestedRequired) != 0 {
		var document interface{}
		if err := json.Unmarshal(body, &document); err != nil {
			return err
		}
		for path, required := range op.NestedRequired {
			for _, object := range objectsAtPath(document, path) {
				for _, name := range required {
					if _, present := object[name]; !present {
						return fmt.Errorf("request is missing required field %q (from bundled Swagger)", path+"."+name)
					}
				}
			}
		}
	}
	if len(op.RequestOneOf) != 0 {
		matching := 0
		choices := make([]string, 0, len(op.RequestOneOf))
		for _, group := range op.RequestOneOf {
			present := true
			for _, name := range group {
				if _, ok := fields[name]; !ok {
					present = false
					break
				}
			}
			if present {
				matching++
			}
			choices = append(choices, strings.Join(group, " + "))
		}
		if matching != 1 {
			return fmt.Errorf("request must match exactly one of %s (from bundled Swagger)", strings.Join(choices, " or "))
		}
	}
	for name, limits := range op.RequestLimits {
		raw, present := fields[name]
		if !present || string(raw) == "null" {
			continue
		}
		if limits.Minimum != nil || limits.Maximum != nil {
			var value float64
			if json.Unmarshal(raw, &value) == nil {
				if limits.Minimum != nil && value < *limits.Minimum {
					return fmt.Errorf("request field %q must be at least %g (from bundled Swagger)", name, *limits.Minimum)
				}
				if limits.Maximum != nil && value > *limits.Maximum {
					return fmt.Errorf("request field %q must be at most %g (from bundled Swagger)", name, *limits.Maximum)
				}
			}
		}
		if limits.MinItems != nil || limits.MaxItems != nil {
			var items []json.RawMessage
			if json.Unmarshal(raw, &items) == nil {
				if limits.MinItems != nil && len(items) < *limits.MinItems {
					return fmt.Errorf("request field %q needs at least %d items (from bundled Swagger)", name, *limits.MinItems)
				}
				if limits.MaxItems != nil && len(items) > *limits.MaxItems {
					return fmt.Errorf("request field %q allows at most %d items (from bundled Swagger)", name, *limits.MaxItems)
				}
			}
		}
	}
	return nil
}

func objectsAtPath(document interface{}, path string) []map[string]interface{} {
	nodes := []interface{}{document}
	for _, part := range strings.Split(path, ".") {
		array := strings.HasSuffix(part, "[]")
		name := strings.TrimSuffix(part, "[]")
		var next []interface{}
		for _, node := range nodes {
			object, ok := node.(map[string]interface{})
			if !ok {
				continue
			}
			value, present := object[name]
			if !present {
				continue
			}
			if array {
				items, ok := value.([]interface{})
				if ok {
					next = append(next, items...)
				}
			} else {
				next = append(next, value)
			}
		}
		nodes = next
	}
	var result []map[string]interface{}
	for _, node := range nodes {
		if object, ok := node.(map[string]interface{}); ok {
			result = append(result, object)
		}
	}
	return result
}

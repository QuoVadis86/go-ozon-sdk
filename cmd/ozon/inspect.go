package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"time"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
)

type methodInfo struct {
	Service      string `json:"service"`
	Method       string `json:"method"`
	Description  string `json:"description,omitempty"`
	Deprecated   bool   `json:"deprecated"`
	Deprecation  string `json:"deprecation,omitempty"`
	RequestType  string `json:"request_type,omitempty"`
	ResponseType string `json:"response_type,omitempty"`
	HasRequest   bool   `json:"has_request"`
}

type serviceEntry struct {
	name  string
	value reflect.Value
}

type cliMetadata struct {
	Methods map[string]string            `json:"methods"`
	Types   map[string]string            `json:"types"`
	Fields  map[string]map[string]string `json:"fields"`
	Enums   map[string][]string          `json:"enums"`
}

//go:embed metadata.json
var metadataBytes []byte

var docs = func() cliMetadata {
	var result cliMetadata
	if err := json.Unmarshal(metadataBytes, &result); err != nil {
		panic(err)
	}
	return result
}()

func methodDetails(serviceName string, method reflect.Method, bound reflect.Value) methodInfo {
	info := methodInfo{Service: serviceName, Method: method.Name, Description: docs.Methods[strings.ToLower(serviceName)+"."+method.Name]}
	for _, paragraph := range strings.Split(info.Description, "\n\n") {
		if paragraph = strings.TrimSpace(paragraph); strings.HasPrefix(paragraph, "Deprecated: ") {
			info.Deprecated = true
			info.Deprecation = strings.TrimPrefix(paragraph, "Deprecated: ")
			break
		}
	}
	t := bound.Type()
	if t.NumIn() == 2 {
		info.HasRequest = true
		info.RequestType = t.In(1).String()
	}
	if t.NumOut() == 2 {
		info.ResponseType = t.Out(0).String()
	}
	return info
}

func listCommand(args []string, out, _ io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print machine-readable method signatures")
	if helped, err := parseFlags(fs, args, out); helped || err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return errors.New("usage: ozon list [--json] [service]")
	}
	if !*asJSON {
		return list(fs.Args(), out)
	}
	client := ozon.NewClient("", "", nil)
	clientValue := reflect.ValueOf(client).Elem()
	var services []serviceEntry
	if fs.NArg() == 1 {
		value, name, err := service(client, fs.Arg(0))
		if err != nil {
			return err
		}
		services = append(services, serviceEntry{name, value})
	} else {
		for i := 0; i < clientValue.NumField(); i++ {
			services = append(services, serviceEntry{clientValue.Type().Field(i).Name, clientValue.Field(i)})
		}
	}
	methods := make([]methodInfo, 0)
	for _, svc := range services {
		for i := 0; i < svc.value.Type().NumMethod(); i++ {
			method := svc.value.Type().Method(i)
			bound := svc.value.Method(i)
			if validMethod(bound.Type()) {
				methods = append(methods, methodDetails(svc.name, method, bound))
			}
		}
	}
	sort.Slice(methods, func(i, j int) bool {
		if methods[i].Service != methods[j].Service {
			return methods[i].Service < methods[j].Service
		}
		return methods[i].Method < methods[j].Method
	})
	return writeJSON(out, methods)
}

func describe(args []string, out io.Writer) error {
	if len(args) != 2 {
		return errors.New("usage: ozon describe <service> <method>")
	}
	client := ozon.NewClient("", "", nil)
	svc, serviceName, err := service(client, args[0])
	if err != nil {
		return err
	}
	for i := 0; i < svc.Type().NumMethod(); i++ {
		method := svc.Type().Method(i)
		bound := svc.Method(i)
		if !strings.EqualFold(method.Name, args[1]) || !validMethod(bound.Type()) {
			continue
		}
		info := methodDetails(serviceName, method, bound)
		command := []string{"ozon", "call"}
		result := struct {
			methodInfo
			RequestSchema  map[string]interface{} `json:"request_schema,omitempty"`
			ResponseSchema map[string]interface{} `json:"response_schema"`
			Call           []string               `json:"call"`
			SchemaNote     string                 `json:"schema_note"`
		}{methodInfo: info, SchemaNote: "Schemas describe SDK JSON fields and known enum values; API-required fields are not inferred."}
		if info.HasRequest {
			result.RequestSchema = schemaDocument(bound.Type().In(1))
			command = append(command, "--input", "-")
		}
		if bound.Type().NumOut() == 2 {
			result.ResponseSchema = schemaDocument(bound.Type().Out(0))
		} else {
			result.ResponseSchema = map[string]interface{}{
				"$schema": "https://json-schema.org/draft/2020-12/schema",
				"type":    "object",
				"properties": map[string]interface{}{
					"ok": map[string]interface{}{"const": true},
				},
			}
		}
		result.Call = append(command, serviceName, method.Name)
		return writeJSON(out, result)
	}
	return fmt.Errorf("unknown method %s.%s (use ozon list %s)", serviceName, args[1], serviceName)
}

func writeJSON(out io.Writer, value interface{}) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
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

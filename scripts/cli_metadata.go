// Command cli_metadata embeds public SDK documentation in the standalone CLI.
// Run with: go run scripts/cli_metadata.go
package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type metadata struct {
	Methods    map[string]string            `json:"methods"`
	Types      map[string]string            `json:"types"`
	Fields     map[string]map[string]string `json:"fields"`
	Enums      map[string][]string          `json:"enums"`
	Operations map[string]operationDoc      `json:"operations"`
}

type endpoint struct {
	path, method string
}

type fieldLimits struct {
	Minimum  *float64 `json:"minimum,omitempty"`
	Maximum  *float64 `json:"maximum,omitempty"`
	MinItems *int     `json:"minItems,omitempty"`
	MaxItems *int     `json:"maxItems,omitempty"`
}

type operationDoc struct {
	Path            string                 `json:"path"`
	HTTPMethod      string                 `json:"http_method"`
	RequestRequired []string               `json:"request_required,omitempty"`
	NestedRequired  map[string][]string    `json:"nested_required,omitempty"`
	RequestOneOf    [][]string             `json:"request_one_of,omitempty"`
	RequestLimits   map[string]fieldLimits `json:"request_limits,omitempty"`
	RequestExample  json.RawMessage        `json:"request_example,omitempty"`
}

func main() {
	meta := metadata{
		Methods:    make(map[string]string),
		Types:      make(map[string]string),
		Fields:     make(map[string]map[string]string),
		Enums:      make(map[string][]string),
		Operations: make(map[string]operationDoc),
	}
	endpoints := make(map[string]endpoint)
	directories, err := os.ReadDir(".")
	check(err)
	for _, dir := range directories {
		if !dir.IsDir() {
			continue
		}
		files, err := filepath.Glob(filepath.Join(dir.Name(), "*.go"))
		check(err)
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
			check(err)
			packageName := parsed.Name.Name
			for _, declaration := range parsed.Decls {
				switch node := declaration.(type) {
				case *ast.FuncDecl:
					if node.Recv != nil && len(node.Recv.List) == 1 && serviceReceiver(node.Recv.List[0].Type) {
						key := packageName + "." + node.Name.Name
						if value, ok := methodEndpoint(node); ok {
							endpoints[key] = value
						}
						if doc := comment(node.Doc); doc != "" {
							meta.Methods[key] = doc
						}
					}
				case *ast.GenDecl:
					for _, spec := range node.Specs {
						switch item := spec.(type) {
						case *ast.TypeSpec:
							name := packageName + "." + item.Name.Name
							if doc := comment(item.Doc); doc != "" {
								meta.Types[name] = doc
							} else if doc := comment(node.Doc); doc != "" {
								meta.Types[name] = doc
							}
							if structure, ok := item.Type.(*ast.StructType); ok {
								for _, field := range structure.Fields.List {
									if field.Tag == nil || len(field.Names) == 0 {
										continue
									}
									tag, err := strconv.Unquote(field.Tag.Value)
									check(err)
									jsonName := strings.Split(reflect.StructTag(tag).Get("json"), ",")[0]
									if jsonName == "-" {
										continue
									}
									if jsonName == "" {
										jsonName = field.Names[0].Name
									}
									if doc := comment(field.Comment); doc != "" {
										if meta.Fields[name] == nil {
											meta.Fields[name] = make(map[string]string)
										}
										meta.Fields[name][jsonName] = doc
									}
								}
							}
						case *ast.ValueSpec:
							kind, ok := item.Type.(*ast.Ident)
							if !ok {
								continue
							}
							for _, value := range item.Values {
								literal, ok := value.(*ast.BasicLit)
								if !ok || literal.Kind != token.STRING {
									continue
								}
								text, err := strconv.Unquote(literal.Value)
								check(err)
								key := packageName + "." + kind.Name
								meta.Enums[key] = append(meta.Enums[key], text)
							}
						}
					}
				}
			}
		}
	}
	for name, values := range meta.Enums {
		sort.Strings(values)
		meta.Enums[name] = values
	}
	meta.Operations = loadOperations(endpoints)
	data, err := json.Marshal(meta)
	check(err)
	check(os.WriteFile("cmd/ozon/metadata.json", data, 0644))
}

func methodEndpoint(method *ast.FuncDecl) (endpoint, bool) {
	if method.Body == nil {
		return endpoint{}, false
	}
	var found endpoint
	ast.Inspect(method.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || (selector.Sel.Name != "Post" && selector.Sel.Name != "Get") {
			return true
		}
		client, ok := selector.X.(*ast.SelectorExpr)
		if !ok || client.Sel.Name != "Client" {
			return true
		}
		literal, ok := call.Args[1].(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return true
		}
		path, err := strconv.Unquote(literal.Value)
		if err == nil {
			found = endpoint{path: path, method: strings.ToLower(selector.Sel.Name)}
		}
		return false
	})
	return found, found.path != ""
}

func loadOperations(endpoints map[string]endpoint) map[string]operationDoc {
	data, err := os.ReadFile("origin/swagger.json")
	check(err)
	var swagger struct {
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}
	check(json.Unmarshal(data, &swagger))
	result := make(map[string]operationDoc)
	for name, endpoint := range endpoints {
		raw := swagger.Paths[endpoint.path][endpoint.method]
		if len(raw) == 0 {
			continue // Compatibility wrappers may target paths absent from this snapshot.
		}
		var operation struct {
			RequestBody struct {
				Content map[string]struct {
					Schema struct {
						Ref string `json:"$ref"`
					} `json:"schema"`
					Example json.RawMessage `json:"example"`
				} `json:"content"`
			} `json:"requestBody"`
		}
		check(json.Unmarshal(raw, &operation))
		doc := operationDoc{Path: endpoint.path, HTTPMethod: strings.ToUpper(endpoint.method)}
		content, ok := operation.RequestBody.Content["application/json"]
		if !ok {
			for _, key := range sortedContentTypes(operation.RequestBody.Content) {
				content = operation.RequestBody.Content[key]
				break
			}
		}
		if content.Schema.Ref != "" {
			schemaName := strings.TrimPrefix(content.Schema.Ref, "#/components/schemas/")
			schemaRaw := swagger.Components.Schemas[schemaName]
			var schema struct {
				Required []string `json:"required"`
				OneOf    []struct {
					Required []string `json:"required"`
				} `json:"oneOf"`
				Properties map[string]fieldLimits `json:"properties"`
			}
			check(json.Unmarshal(schemaRaw, &schema))
			doc.RequestRequired = schema.Required
			doc.NestedRequired = collectNestedRequired("", schemaRaw, swagger.Components.Schemas, 0)
			for _, choice := range schema.OneOf {
				if len(choice.Required) != 0 {
					doc.RequestOneOf = append(doc.RequestOneOf, choice.Required)
				}
			}
			for field, limits := range schema.Properties {
				if limits.Minimum != nil || limits.Maximum != nil || limits.MinItems != nil || limits.MaxItems != nil {
					if doc.RequestLimits == nil {
						doc.RequestLimits = make(map[string]fieldLimits)
					}
					doc.RequestLimits[field] = limits
				}
			}
		}
		if len(content.Example) != 0 && len(content.Example) <= 2048 {
			doc.RequestExample = content.Example
		}
		result[name] = doc
	}
	return result
}

func collectNestedRequired(path string, raw json.RawMessage, schemas map[string]json.RawMessage, depth int) map[string][]string {
	result := make(map[string][]string)
	var visit func(string, json.RawMessage, int)
	visit = func(prefix string, data json.RawMessage, level int) {
		if level > 5 || len(data) == 0 {
			return
		}
		var node struct {
			Ref        string                     `json:"$ref"`
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
			Items      json.RawMessage            `json:"items"`
		}
		if json.Unmarshal(data, &node) != nil {
			return
		}
		if node.Ref != "" {
			name := strings.TrimPrefix(node.Ref, "#/components/schemas/")
			if replacement := schemas[name]; len(replacement) != 0 {
				visit(prefix, replacement, level+1)
			}
			return
		}
		if prefix != "" && len(node.Required) != 0 {
			result[prefix] = node.Required
		}
		for name, child := range node.Properties {
			childPath := name
			if prefix != "" {
				childPath = prefix + "." + name
			}
			visit(childPath, child, level+1)
		}
		if len(node.Items) != 0 {
			visit(prefix+"[]", node.Items, level+1)
		}
	}
	visit(path, raw, depth)
	if len(result) == 0 {
		return nil
	}
	return result
}

func sortedContentTypes[T any](content map[string]T) []string {
	keys := make([]string, 0, len(content))
	for key := range content {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func serviceReceiver(expression ast.Expr) bool {
	if pointer, ok := expression.(*ast.StarExpr); ok {
		expression = pointer.X
	}
	name, ok := expression.(*ast.Ident)
	return ok && name.Name == "Service"
}

func comment(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	return strings.TrimSpace(group.Text())
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

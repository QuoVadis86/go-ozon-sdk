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
	Methods map[string]string            `json:"methods"`
	Types   map[string]string            `json:"types"`
	Fields  map[string]map[string]string `json:"fields"`
	Enums   map[string][]string          `json:"enums"`
}

func main() {
	meta := metadata{
		Methods: make(map[string]string),
		Types:   make(map[string]string),
		Fields:  make(map[string]map[string]string),
		Enums:   make(map[string][]string),
	}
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
						if doc := comment(node.Doc); doc != "" {
							meta.Methods[packageName+"."+node.Name.Name] = doc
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
	data, err := json.Marshal(meta)
	check(err)
	check(os.WriteFile("cmd/ozon/metadata.json", data, 0644))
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

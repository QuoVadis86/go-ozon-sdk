package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
)

func listCommand(args []string, out, _ io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print machine-readable method signatures")
	if helped, err := parseFlags(fs, args, out); helped || err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return errors.New("usage: ozon list [--json] [service]")
	}
	serviceName := ""
	if fs.NArg() == 1 {
		serviceName = fs.Arg(0)
	}
	methods, err := catalogMethods(serviceName)
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(out, methods)
	}
	for _, method := range methods {
		line := method.Service + "." + method.Method
		if method.HasRequest {
			line += " " + method.RequestType
		}
		if _, err := fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	return nil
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
			Path           string                 `json:"path,omitempty"`
			HTTPMethod     string                 `json:"http_method,omitempty"`
			RequestSchema  map[string]interface{} `json:"request_schema,omitempty"`
			ResponseSchema map[string]interface{} `json:"response_schema"`
			Call           []string               `json:"call"`
			SchemaNote     string                 `json:"schema_note"`
		}{methodInfo: info, SchemaNote: "Field shapes come from the SDK; request constraints come from the bundled Swagger and may be incomplete."}
		op := operationFor(serviceName, method.Name)
		result.Path, result.HTTPMethod = op.Path, op.HTTPMethod
		if info.HasRequest {
			result.RequestSchema = schemaDocument(bound.Type().In(1))
			addRequestConstraints(result.RequestSchema, op)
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

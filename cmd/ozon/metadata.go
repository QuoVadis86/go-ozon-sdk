package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

type cliMetadata struct {
	Methods    map[string]string            `json:"methods"`
	Types      map[string]string            `json:"types"`
	Fields     map[string]map[string]string `json:"fields"`
	Enums      map[string][]string          `json:"enums"`
	Operations map[string]operationDoc      `json:"operations"`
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

func operationFor(serviceName, methodName string) operationDoc {
	return docs.Operations[strings.ToLower(serviceName)+"."+methodName]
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

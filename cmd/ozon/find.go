package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"sort"
	"strings"
	"time"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
)

type findMatch struct {
	Service         string          `json:"service"`
	Method          string          `json:"method"`
	Summary         string          `json:"summary"`
	Deprecated      bool            `json:"deprecated"`
	Effect          string          `json:"effect"`
	Path            string          `json:"path,omitempty"`
	HTTPMethod      string          `json:"http_method,omitempty"`
	RequestRequired []string        `json:"request_required,omitempty"`
	RequiredPaths   []string        `json:"request_required_paths,omitempty"`
	RequestOneOf    [][]string      `json:"request_one_of,omitempty"`
	RequestTemplate json.RawMessage `json:"request_template,omitempty"`
	TemplateSource  string          `json:"template_source,omitempty"`
	RequestParams   []fieldHint     `json:"request_parameters,omitempty"`
	ResponseFields  []string        `json:"response_fields"`
	ResponsePaths   []string        `json:"response_paths,omitempty"`
	Pagination      string          `json:"pagination,omitempty"`
	Interpretation  string          `json:"interpretation,omitempty"`
	HistoryDays     int             `json:"history_window_days,omitempty"`
	Call            []string        `json:"call"`
}

func findCommand(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("find", flag.ContinueOnError)
	limit := fs.Int("limit", 3, "maximum matching methods (1-10)")
	if helped, err := parseFlags(fs, args, out); helped || err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("usage: ozon find [--limit N] <keywords>")
	}
	if *limit < 1 || *limit > 10 {
		return errors.New("--limit must be between 1 and 10")
	}
	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		return errors.New("search keywords cannot be empty")
	}
	methods, err := catalogMethods("")
	if err != nil {
		return err
	}
	matches := rankMethods(methods, query, *limit)
	client := ozon.NewClient("", "", nil)
	result := make([]findMatch, 0, len(matches))
	now := time.Now().UTC()
	for index, info := range matches {
		match, err := buildFindMatch(client, info, index == 0, now)
		if err != nil {
			return err
		}
		result = append(result, match)
	}
	hint := ""
	if len(result) == 0 {
		hint = "No keyword match. Try fewer API keywords or inspect ozon list --json."
	}
	return writeJSON(out, struct {
		Query   string      `json:"query"`
		Matches []findMatch `json:"matches"`
		Hint    string      `json:"hint,omitempty"`
	}{Query: query, Matches: result, Hint: hint})
}

func buildFindMatch(client *ozon.Client, info methodInfo, detailed bool, now time.Time) (findMatch, error) {
	guide := methodGuides[info.Service+"."+info.Method]
	op := operationFor(info.Service, info.Method)
	match := findMatch{
		Service: info.Service, Method: info.Method, Summary: firstSummary(info.Description),
		Deprecated: info.Deprecated, Effect: guide.Effect, Path: op.Path, HTTPMethod: op.HTTPMethod,
		RequestRequired: op.RequestRequired, RequestOneOf: op.RequestOneOf,
		Call: []string{"ozon", "call"},
	}
	if guide.Summary != "" {
		match.Summary = guide.Summary
	}
	if match.Effect == "" {
		match.Effect = "unknown"
	}
	for _, name := range op.RequestRequired {
		match.RequiredPaths = append(match.RequiredPaths, name)
	}
	for prefix, names := range op.NestedRequired {
		for _, name := range names {
			match.RequiredPaths = append(match.RequiredPaths, prefix+"."+name)
		}
	}
	sort.Strings(match.RequiredPaths)
	if info.HasRequest {
		match.Call = append(match.Call, "--input", "-")
	}
	match.Call = append(match.Call, info.Service, info.Method)
	if detailed {
		match.ResponsePaths = guide.ResponsePaths
		match.Pagination = guide.Pagination
		match.Interpretation = guide.Interpretation
		match.HistoryDays = guide.HistoryDays
		match.RequestTemplate, match.TemplateSource = guide.requestTemplate(op.RequestExample, now)
	}
	svc, _, err := service(client, info.Service)
	if err != nil {
		return findMatch{}, err
	}
	method := svc.MethodByName(info.Method)
	if detailed && method.IsValid() && info.HasRequest {
		requestSchema := schemaDocument(method.Type().In(1))
		addRequestConstraints(requestSchema, op)
		match.RequestParams = requestFieldHints(requestSchema, op)
	}
	if method.IsValid() && method.Type().NumOut() == 2 {
		responseSchema := schemaDocument(method.Type().Out(0))
		match.ResponseFields = rootSchemaFields(responseSchema)
		if detailed && len(match.ResponsePaths) == 0 {
			match.ResponsePaths = responsePathPreview(responseSchema)
		}
	} else {
		match.ResponseFields = []string{"ok"}
	}
	return match, nil
}

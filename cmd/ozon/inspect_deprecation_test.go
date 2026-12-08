package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestDiscoveryMarksDeprecatedMethods(t *testing.T) {
	noCredentials := func(string) string { return "" }
	var out bytes.Buffer
	if err := run(context.Background(), []string{"list", "--json", "Finance"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var methods []methodInfo
	if err := json.Unmarshal(out.Bytes(), &methods); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, method := range methods {
		if method.Method == "GetRealizationReportV1" {
			found = true
			if !method.Deprecated || !strings.Contains(method.Deprecation, "/v1/report/finance/realization/list") {
				t.Fatalf("old report method lacks deprecation metadata: %+v", method)
			}
		}
	}
	if !found {
		t.Fatal("old report method not listed")
	}
	out.Reset()
	if err := run(context.Background(), []string{"describe", "Finance", "GetRealizationReportV1"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var detail methodInfo
	if err := json.Unmarshal(out.Bytes(), &detail); err != nil || !detail.Deprecated {
		t.Fatalf("describe lacks deprecated flag: %+v, %v", detail, err)
	}
	out.Reset()
	if err := run(context.Background(), []string{"describe", "Beta", "ReportFinanceRealizationList"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	detail = methodInfo{}
	if err := json.Unmarshal(out.Bytes(), &detail); err != nil || detail.Deprecated {
		t.Fatalf("new report method marked deprecated: %+v, %v", detail, err)
	}
}

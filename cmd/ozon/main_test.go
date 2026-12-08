package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func credentials(key string) string {
	switch key {
	case "OZON_CLIENT_ID":
		return "test-client"
	case "OZON_API_KEY":
		return "test-key"
	default:
		return ""
	}
}

func TestList(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"list", "seller"}, credentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Seller.SellerInfo\n") {
		t.Fatalf("missing method: %s", out.String())
	}
	if strings.Contains(out.String(), "Product.") {
		t.Fatalf("unexpected service: %s", out.String())
	}
	out.Reset()
	if err := run(context.Background(), []string{"list"}, credentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if count := len(strings.Split(strings.TrimSpace(out.String()), "\n")); count < 277 {
		t.Fatalf("only %d methods listed", count)
	}
}

func TestMachineReadableDiscovery(t *testing.T) {
	noCredentials := func(string) string { return "" }
	var out bytes.Buffer
	if err := run(context.Background(), []string{"list", "--json", "Product"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var methods []methodInfo
	if err := json.Unmarshal(out.Bytes(), &methods); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, method := range methods {
		if method.Service != "Product" {
			t.Fatalf("unexpected service: %s", method.Service)
		}
		if method.Method == "GetProductList" {
			found = method.HasRequest && strings.Contains(method.RequestType, "V3GetProductListRequest") && strings.Contains(method.ResponseType, "V3GetProductListResponse")
		}
	}
	if !found {
		t.Fatal("method signature not discoverable")
	}
	out.Reset()
	if err := run(context.Background(), []string{"describe", "product", "getproductlist"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var detail struct {
		methodInfo
		RequestSchema  map[string]interface{} `json:"request_schema"`
		ResponseSchema map[string]interface{} `json:"response_schema"`
		Call           []string               `json:"call"`
	}
	if err := json.Unmarshal(out.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	props := detail.RequestSchema["properties"].(map[string]interface{})
	if props["limit"].(map[string]interface{})["type"] != "integer" || props["filter"] == nil {
		t.Fatalf("request schema: %v", props)
	}
	if props["limit"].(map[string]interface{})["description"] == nil {
		t.Fatal("request field description is missing")
	}
	defs := detail.RequestSchema["$defs"].(map[string]interface{})
	filter := defs["product.V3GetProductListRequestFilter"].(map[string]interface{})["properties"].(map[string]interface{})
	visibility := filter["visibility"].(map[string]interface{})
	if len(visibility["enum"].([]interface{})) == 0 {
		t.Fatal("known enum values are missing")
	}
	responseProps := detail.ResponseSchema["properties"].(map[string]interface{})
	if responseProps["result"] == nil || detail.RequestSchema["$defs"] == nil || detail.ResponseSchema["$defs"] == nil {
		t.Fatal("nested request/response types are missing")
	}
	if strings.Join(detail.Call, " ") != "ozon call --input - Product GetProductList" {
		t.Fatalf("call instructions: %v", detail.Call)
	}
	out.Reset()
	if err := run(context.Background(), []string{"describe", "Seller", "SellerInfo"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	detail = struct {
		methodInfo
		RequestSchema  map[string]interface{} `json:"request_schema"`
		ResponseSchema map[string]interface{} `json:"response_schema"`
		Call           []string               `json:"call"`
	}{}
	if err := json.Unmarshal(out.Bytes(), &detail); err != nil || detail.HasRequest || detail.RequestSchema != nil {
		t.Fatalf("bodyless method: %v, %v", detail, err)
	}
	if err := run(context.Background(), []string{"describe", "Seller", "NotAMethod"}, noCredentials, nil, &out, io.Discard); err == nil {
		t.Fatal("unknown method accepted")
	}
}

func TestEveryListedMethodCanBeDescribed(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"list", "--json"}, credentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var methods []methodInfo
	if err := json.Unmarshal(out.Bytes(), &methods); err != nil {
		t.Fatal(err)
	}
	for _, method := range methods {
		out.Reset()
		if err := run(context.Background(), []string{"describe", method.Service, method.Method}, credentials, nil, &out, io.Discard); err != nil {
			t.Fatalf("%s.%s: %v", method.Service, method.Method, err)
		}
		if !json.Valid(out.Bytes()) {
			t.Fatalf("%s.%s returned invalid JSON", method.Service, method.Method)
		}
	}
}

func TestCallTypedRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/product/list" || r.Method != http.MethodPost {
			t.Errorf("request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Client-Id") != "test-client" || r.Header.Get("Api-Key") != "test-key" || r.Header.Get("x-o3-language") != "zh-Hans" {
			t.Errorf("headers: %#v", r.Header)
		}
		var body struct {
			Limit int64 `json:"limit"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Limit != 10 {
			t.Errorf("body: %+v, %v", body, err)
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	var out bytes.Buffer
	err := run(context.Background(), []string{"call", "--base-url", server.URL, "--language", "zh-Hans", "--input", "-", "product", "GetProductList"}, credentials, strings.NewReader(`{"limit":10}`), &out, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("invalid JSON: %s", out.String())
	}
}

func TestDryRunValidatesWithoutCredentialsOrNetwork(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
	}))
	defer server.Close()
	noCredentials := func(string) string { return "" }
	var out bytes.Buffer
	err := run(context.Background(), []string{"call", "--dry-run", "--base-url", server.URL, "--data", `{"filter":{},"limit":10}`, "Product", "GetProductList"}, noCredentials, nil, &out, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var preview struct {
		Service string          `json:"service"`
		Method  string          `json:"method"`
		Request json.RawMessage `json:"request"`
	}
	if err := json.Unmarshal(out.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	var request struct {
		Limit int64 `json:"limit"`
	}
	if err := json.Unmarshal(preview.Request, &request); err != nil || preview.Service != "Product" || preview.Method != "GetProductList" || request.Limit != 10 {
		t.Fatalf("preview: %+v, %v", preview, err)
	}
	if requests != 0 {
		t.Fatal("dry run contacted the API")
	}
	out.Reset()
	if err := run(context.Background(), []string{"call", "--dry-run", "Seller", "SellerInfo"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"request": null`) {
		t.Fatalf("bodyless preview: %s", out.String())
	}
	if err := run(context.Background(), []string{"call", "--dry-run", "--data", `{"unknown":1}`, "Product", "GetProductList"}, noCredentials, nil, &out, io.Discard); err == nil {
		t.Fatal("invalid request accepted by dry run")
	}
}

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"version"}, credentials, nil, &out, io.Discard); err != nil || out.String() != version+"\n" {
		t.Fatalf("version: %q, %v", out.String(), err)
	}
}

func TestCallNoBodyAndErrorOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/seller/info":
			_, _ = io.WriteString(w, `{"company":{"name":"Example"}}`)
		case "/v1/seller-actions/update/discount":
			_, _ = io.WriteString(w, `{}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	var out bytes.Buffer
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "seller", "SellerInfo"}, credentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Example") {
		t.Fatalf("response: %s", out.String())
	}
	out.Reset()
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--data", `{}`, "promo", "SellerActionsUpdateDiscount"}, credentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out.String() != "{\"ok\":true}\n" {
		t.Fatalf("response: %s", out.String())
	}
}

func TestCallRejectsInvalidInputBeforeNetwork(t *testing.T) {
	var out bytes.Buffer
	cases := [][]string{
		{"call", "--data", `{"unknown":1}`, "product", "GetProductList"},
		{"call", "--data", `null`, "product", "GetProductList"},
		{"call", "--data", `{} {}`, "product", "GetProductList"},
		{"call", "product", "GetProductList"},
		{"call", "--data", `{}`, "seller", "SellerInfo"},
		{"call", "--language", "XX", "seller", "SellerInfo"},
	}
	for _, args := range cases {
		if err := run(context.Background(), args, credentials, nil, &out, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
	if err := run(context.Background(), []string{"call", "seller", "SellerInfo"}, func(string) string { return "" }, nil, &out, io.Discard); err == nil {
		t.Fatal("expected missing credential error")
	}
}

func TestCallReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"code":7,"message":"denied"}`)
	}))
	defer server.Close()
	var out bytes.Buffer
	err := run(context.Background(), []string{"call", "--base-url", server.URL, "seller", "SellerInfo"}, credentials, nil, &out, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "denied") || out.Len() != 0 {
		t.Fatalf("error: %v, stdout: %s", err, out.String())
	}
}

func TestOutputFileOnlyAfterSuccessfulCall(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path == "/v1/seller/info" {
			_, _ = io.WriteString(w, `{"company":{"name":"Example"}}`)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"code":7,"message":"invalid limit"}`)
	}))
	defer server.Close()
	dir := t.TempDir()
	successPath := filepath.Join(dir, "nested", "response.json")
	var out bytes.Buffer
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--output", successPath, "Seller", "SellerInfo"}, credentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	stored, err := os.ReadFile(successPath)
	if err != nil || !bytes.Equal(stored, out.Bytes()) || !json.Valid(stored) {
		t.Fatalf("stored response: %v, %q", err, stored)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(successPath)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("output permissions: %v, %v", info, err)
		}
	}
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--output", successPath, "Seller", "SellerInfo"}, credentials, nil, &out, io.Discard); err == nil || requests != 1 {
		t.Fatalf("existing output was overwritten or call was sent: %v, %d", err, requests)
	}
	failurePath := filepath.Join(dir, "failure.json")
	out.Reset()
	err = run(context.Background(), []string{"call", "--base-url", server.URL, "--output", failurePath, "--data", `{"filter":{},"limit":-1}`, "Product", "GetProductList"}, credentials, nil, &out, io.Discard)
	if err == nil || out.Len() != 0 {
		t.Fatalf("failed call: %v, stdout: %q", err, out.String())
	}
	if _, err := os.Stat(failurePath); !os.IsNotExist(err) {
		t.Fatalf("failure created response file: %v", err)
	}
	if err := run(context.Background(), []string{"call", "--dry-run", "--output", failurePath, "Seller", "SellerInfo"}, credentials, nil, &out, io.Discard); err == nil {
		t.Fatal("dry-run accepted --output")
	}
}

func TestFlagErrorsDoNotPolluteStructuredStderr(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := run(context.Background(), []string{"call", "--unknown"}, credentials, nil, &out, &stderr); err == nil || stderr.Len() != 0 {
		t.Fatalf("flag parsing wrote plain stderr: %q, %v", stderr.String(), err)
	}
	if err := run(context.Background(), []string{"profile", "add", "--unknown"}, credentials, nil, &out, &stderr); err == nil || stderr.Len() != 0 {
		t.Fatalf("profile flag parsing wrote plain stderr: %q, %v", stderr.String(), err)
	}
	if err := run(context.Background(), []string{"list", "--unknown"}, credentials, nil, &out, &stderr); err == nil || stderr.Len() != 0 {
		t.Fatalf("list flag parsing wrote plain stderr: %q, %v", stderr.String(), err)
	}
	out.Reset()
	if err := run(context.Background(), []string{"call", "-h"}, credentials, nil, &out, &stderr); err != nil || !strings.Contains(out.String(), "-output") {
		t.Fatalf("call help: %q, %v", out.String(), err)
	}
}

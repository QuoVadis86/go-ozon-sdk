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
	"strings"
	"testing"
)

func TestFindGivesCompactTaskGuide(t *testing.T) {
	for _, tc := range []struct {
		query, service, method, effect string
	}{
		{"所有库存", "Prices", "GetProductInfoStocks", "read"},
		{"上架额度", "Product", "GetUploadQuota", "read"},
		{"今天还能上架多少", "Product", "GetUploadQuota", "read"},
		{"更新库存", "Prices", "ProductsStocksV2", "write"},
		{"FBS订单", "FBS", "PostingFbsList", "read"},
		{"查询退货列表", "Returns", "ReturnsList", "unknown"},
		{"商品详情", "Product", "GetProductInfoList", "unknown"},
		{"商品属性", "Product", "GetProductAttributesV4", "unknown"},
		{"FBO订单", "FBO", "PostingFbpList", "unknown"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(context.Background(), []string{"find", tc.query}, nil, nil, &out, io.Discard); err != nil {
				t.Fatal(err)
			}
			var result struct {
				Matches []findMatch `json:"matches"`
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Matches) == 0 || result.Matches[0].Service != tc.service || result.Matches[0].Method != tc.method || result.Matches[0].Effect != tc.effect {
				t.Fatalf("unexpected search result: %s", out.String())
			}
			if result.Matches[0].Path == "" || len(result.Matches[0].ResponseFields) == 0 || len(result.Matches[0].Call) == 0 {
				t.Fatalf("incomplete method guide: %+v", result.Matches[0])
			}
			if out.Len() > 4000 {
				t.Fatalf("task guide is too large: %d bytes", out.Len())
			}
		})
	}
}

func TestFindListQueryDoesNotSuggestDetailMethod(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"find", "查询退货列表"}, nil, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Matches []findMatch `json:"matches"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	for _, match := range result.Matches {
		if !strings.Contains(strings.ToLower(match.Method), "list") {
			t.Fatalf("detail method suggested for list query: %s", match.Method)
		}
	}
}

func TestFindDoesNotOfferSwaggerExampleForWrite(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"find", "更新库存"}, nil, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Matches []findMatch `json:"matches"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) == 0 || len(result.Matches[0].RequestTemplate) != 0 {
		t.Fatalf("write operation exposed a runnable example: %+v", result.Matches)
	}
}

func TestFindFBSOrdersTemplatePassesDryRun(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"find", "FBS订单"}, nil, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Matches []findMatch `json:"matches"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) == 0 {
		t.Fatalf("no FBS match: %s", out.String())
	}
	match := result.Matches[0]
	if !strings.Contains(strings.Join(match.RequiredPaths, ","), "filter.since") || !strings.Contains(strings.Join(match.RequiredPaths, ","), "filter.to") {
		t.Fatalf("nested requirements missing: %+v", match)
	}
	out.Reset()
	if err := run(context.Background(), []string{"call", "--dry-run", "--data", string(match.RequestTemplate), "FBS", "PostingFbsList"}, func(string) string { return "" }, nil, &out, io.Discard); err != nil {
		t.Fatalf("maintained request template fails dry run: %v", err)
	}
	if err := run(context.Background(), []string{"call", "--dry-run", "--data", `{"filter":{},"limit":1}`, "FBS", "PostingFbsList"}, func(string) string { return "" }, nil, &out, io.Discard); err == nil || !strings.Contains(err.Error(), "filter.since") && !strings.Contains(err.Error(), "filter.to") {
		t.Fatalf("missing date filter was accepted: %v", err)
	}
}

func TestFindReviewTemplateHasValidDateFilters(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"find", "评价列表"}, nil, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Matches []findMatch `json:"matches"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) == 0 || result.Matches[0].Method != "ReviewListV2" {
		t.Fatalf("unexpected review match: %s", out.String())
	}
	var request struct {
		Filters struct {
			From string `json:"published_from"`
			To   string `json:"published_to"`
		} `json:"filters"`
	}
	if err := json.Unmarshal(result.Matches[0].RequestTemplate, &request); err != nil || request.Filters.From == "" || request.Filters.To == "" {
		t.Fatalf("invalid review date filter: %s, %v", result.Matches[0].RequestTemplate, err)
	}
	out.Reset()
	if err := run(context.Background(), []string{"call", "--dry-run", "--data", string(result.Matches[0].RequestTemplate), "Review", "ReviewListV2"}, func(string) string { return "" }, nil, &out, io.Discard); err != nil {
		t.Fatalf("review template fails dry run: %v", err)
	}
}

func TestDescribeAndDryRunUseSwaggerRequestConstraints(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"describe", "Prices", "GetProductInfoStocksByWarehouseFbsV2"}, nil, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var detail struct {
		RequestSchema map[string]interface{} `json:"request_schema"`
	}
	if err := json.Unmarshal(out.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if len(detail.RequestSchema["required"].([]interface{})) != 1 || len(detail.RequestSchema["oneOf"].([]interface{})) != 2 {
		t.Fatalf("missing Swagger constraints: %s", out.String())
	}
	noCredentials := func(string) string { return "" }
	for _, tc := range []struct{ body, want string }{
		{`{"limit":1000}`, "one of sku or offer_id"},
		{`{"limit":1001,"offer_id":["x"]}`, "at most 1000"},
		{`{"offer_id":["x"]}`, "required field \"limit\""},
	} {
		out.Reset()
		err := run(context.Background(), []string{"call", "--dry-run", "--data", tc.body, "Prices", "GetProductInfoStocksByWarehouseFbsV2"}, noCredentials, nil, &out, io.Discard)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("request %s: %v", tc.body, err)
		}
	}
	out.Reset()
	if err := run(context.Background(), []string{"call", "--dry-run", "--data", `{"limit":1000,"offer_id":["x"]}`, "prices", "getproductinfostocksbywarehousefbsv2"}, noCredentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"method": "GetProductInfoStocksByWarehouseFbsV2"`) {
		t.Fatalf("method name was not normalized: %s", out.String())
	}
}

func TestCallOutputOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"company":{"name":"Example"}}`)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "response.json")
	var out bytes.Buffer
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--output", path, "--output-only", "Seller", "SellerInfo"}, credentials, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !json.Valid(data) || out.Len() != 0 {
		t.Fatalf("output-only: stdout=%q, file=%q, error=%v", out.String(), data, err)
	}
	if err := run(context.Background(), []string{"call", "--output-only", "Seller", "SellerInfo"}, credentials, nil, &out, io.Discard); err == nil {
		t.Fatal("--output-only without --output was accepted")
	}
}

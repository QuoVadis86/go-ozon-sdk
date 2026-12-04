package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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

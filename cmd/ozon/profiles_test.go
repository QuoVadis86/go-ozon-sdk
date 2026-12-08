package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeProfileConfig(t *testing.T, mode os.FileMode, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProfileSelectionAndListing(t *testing.T) {
	path := writeProfileConfig(t, 0600, `{"profiles":{"shop-b":{"client_id":"b-id","api_key":"b-key"},"shop-a":{"client_id":"a-id","api_key":"a-key"}}}`)
	getenv := func(key string) string {
		switch key {
		case "OZON_CONFIG":
			return path
		case "OZON_PROFILE":
			return "shop-b"
		default:
			return credentials(key)
		}
	}
	var out bytes.Buffer
	if err := run(context.Background(), []string{"profiles"}, getenv, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out.String() != "shop-a\nshop-b\n" {
		t.Fatalf("profile names: %q", out.String())
	}
	out.Reset()
	if err := run(context.Background(), []string{"config-path"}, getenv, nil, &out, io.Discard); err != nil || strings.TrimSpace(out.String()) != path {
		t.Fatalf("config path: %q, %v", out.String(), err)
	}
	seen := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Header.Get("Client-Id") + ":" + r.Header.Get("Api-Key")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	out.Reset()
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "seller", "SellerInfo"}, getenv, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got := <-seen; got != "b-id:b-key" {
		t.Fatalf("default profile credentials: %q", got)
	}
	if strings.Contains(out.String(), "b-key") {
		t.Fatal("response contains a credential")
	}
	out.Reset()
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--profile", "shop-a", "--config", path, "seller", "SellerInfo"}, getenv, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got := <-seen; got != "a-id:a-key" {
		t.Fatalf("explicit profile credentials: %q", got)
	}
}

func TestProfileErrors(t *testing.T) {
	missing := writeProfileConfig(t, 0600, `{"profiles":{"shop-a":{"client_id":"a-id","api_key":"a-key"}}}`)
	if _, _, err := credentialsFor("unknown", missing, credentials); err == nil || !strings.Contains(err.Error(), "unknown profile") {
		t.Fatalf("unknown profile error: %v", err)
	}
	incomplete := writeProfileConfig(t, 0600, `{"profiles":{"shop-a":{"client_id":"a-id"}}}`)
	if _, _, err := credentialsFor("shop-a", incomplete, credentials); err == nil || !strings.Contains(err.Error(), "needs client_id and api_key") {
		t.Fatalf("incomplete profile error: %v", err)
	}
	invalid := writeProfileConfig(t, 0600, `{"profiles":{}} {}`)
	if _, err := readProfiles(invalid); err == nil {
		t.Fatal("expected invalid JSON error")
	}
	if runtime.GOOS != "windows" {
		insecure := writeProfileConfig(t, 0644, `{"profiles":{}}`)
		if _, err := readProfiles(insecure); err == nil || !strings.Contains(err.Error(), "chmod 600") {
			t.Fatalf("insecure file error: %v", err)
		}
	}
}

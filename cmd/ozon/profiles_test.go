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

func testProfileEnv(path string) func(string) string {
	return func(key string) string {
		switch key {
		case "OZON_CONFIG":
			return path
		case "SHOP_A_KEY":
			return "a-secret"
		case "SHOP_B_KEY":
			return "b-secret"
		default:
			return credentials(key)
		}
	}
}

func TestEncryptedProfileLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	getenv := testProfileEnv(path)
	var out, stderr bytes.Buffer
	for _, args := range [][]string{
		{"profile", "add", "--client-id", "b-id", "--api-key-env", "SHOP_B_KEY", "shop-b"},
		{"profile", "add", "--client-id", "a-id", "--api-key-env", "SHOP_A_KEY", "shop-a"},
	} {
		out.Reset()
		if err := run(context.Background(), args, getenv, nil, &out, &stderr); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"a-secret", "b-secret", "shop-a", "shop-b"} {
		if bytes.Contains(data, []byte(secret)) {
			t.Fatalf("vault contains plaintext %q", secret)
		}
	}
	if !json.Valid(data) {
		t.Fatal("vault is not JSON")
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("vault mode: %v, %v", info, err)
		}
	}
	out.Reset()
	if err := run(context.Background(), []string{"profile", "list"}, getenv, nil, &out, &stderr); err != nil || out.String() != "shop-a\nshop-b\n" {
		t.Fatalf("profiles: %q, %v", out.String(), err)
	}
	seen := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Header.Get("Client-Id") + ":" + r.Header.Get("Api-Key")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--profile", "shop-a", "seller", "SellerInfo"}, getenv, nil, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if got := <-seen; got != "a-id:a-secret" {
		t.Fatalf("wrong credentials: %q", got)
	}
	if err := run(context.Background(), []string{"profile", "add", "--client-id", "x", "--api-key-env", "SHOP_A_KEY", "shop-a"}, getenv, nil, &out, &stderr); err == nil {
		t.Fatal("duplicate profile was accepted")
	}
	if err := run(context.Background(), []string{"profile", "set", "--client-id", "new-id", "--api-key-env", "SHOP_A_KEY", "shop-a"}, getenv, nil, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--profile", "shop-a", "seller", "SellerInfo"}, getenv, nil, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if got := <-seen; got != "new-id:a-secret" {
		t.Fatalf("updated credentials: %q", got)
	}
	if err := run(context.Background(), []string{"profile", "remove", "shop-b"}, getenv, nil, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run(context.Background(), []string{"profiles"}, getenv, nil, &out, &stderr); err != nil || out.String() != "shop-a\n" {
		t.Fatalf("profiles after remove: %q, %v", out.String(), err)
	}
}

func TestMachineKeyAndTamper(t *testing.T) {
	localKey, err := machineKey()
	if err != nil {
		t.Fatal(err)
	}
	repeatedKey, err := machineKey()
	if err != nil || !bytes.Equal(localKey, repeatedKey) {
		t.Fatalf("local machine key changed between initializations: %v", err)
	}
	first := deriveMachineKey("machine-a", "user-a")
	if !bytes.Equal(first, deriveMachineKey("machine-a", "user-a")) {
		t.Fatal("machine key changed for the same machine and user")
	}
	if bytes.Equal(first, deriveMachineKey("machine-b", "user-a")) || bytes.Equal(first, deriveMachineKey("machine-a", "user-b")) {
		t.Fatal("machine key did not change with machine or user")
	}
	path := filepath.Join(t.TempDir(), "config.json")
	config := profileConfig{Profiles: map[string]profileCredentials{"shop": {ClientID: "id", APIKey: "secret"}}}
	if err := saveVault(path, config); err != nil {
		t.Fatal(err)
	}
	if recovered, err := loadVault(path); err != nil || recovered.Profiles["shop"].APIKey != "secret" {
		t.Fatalf("same machine cannot recover credentials: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var envelope vaultFile
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatal(err)
	}
	changed := "A"
	if envelope.Ciphertext[0] == 'A' {
		changed = "B"
	}
	envelope.Ciphertext = changed + envelope.Ciphertext[1:]
	data, _ = json.Marshal(envelope)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadVault(path); err == nil {
		t.Fatal("tampered vault accepted")
	}
}

func TestPlaintextProfilesRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"profiles":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadVault(path); err == nil || !strings.Contains(err.Error(), "not encrypted") {
		t.Fatalf("plaintext detection: %v", err)
	}
}

func TestVaultRejectsInsecurePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses ACLs")
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadVault(path); err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Fatalf("insecure vault error: %v", err)
	}
}

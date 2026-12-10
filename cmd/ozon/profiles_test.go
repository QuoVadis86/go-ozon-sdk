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
	"time"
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
	displayExpiresAt := time.Now().UTC().Add(24 * time.Hour)
	expiresAt := displayExpiresAt.Format(time.RFC3339Nano)
	seen := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/roles" {
			_, _ = io.WriteString(w, `{"expires_at":"`+expiresAt+`","roles":[{"name":"Admin"}]}`)
			return
		}
		seen <- r.Header.Get("Client-Id") + ":" + r.Header.Get("Api-Key")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	for _, args := range [][]string{
		{"profile", "add", "--base-url", server.URL, "--client-id", "b-id", "--api-key-env", "SHOP_B_KEY", "shop-b"},
		{"profile", "add", "--base-url", server.URL, "--client-id", "a-id", "--api-key-env", "SHOP_A_KEY", "shop-a"},
	} {
		out.Reset()
		if err := run(context.Background(), args, getenv, nil, &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "API key expires "+expiresAt) {
			t.Fatalf("save did not show expiration: %q", out.String())
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"a-secret", "b-secret", "shop-a", "shop-b", expiresAt} {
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
	if err := run(context.Background(), []string{"profile", "list"}, getenv, nil, &out, &stderr); err != nil || !strings.Contains(out.String(), "EXPIRES AT (UTC)") || !strings.Contains(out.String(), "shop-a") || !strings.Contains(out.String(), "shop-b") || !strings.Contains(out.String(), "unexpired") || !strings.Contains(out.String(), displayExpiresAt.Format(time.RFC3339)) {
		t.Fatalf("profiles: %q, %v", out.String(), err)
	}
	out.Reset()
	if err := run(context.Background(), []string{"profile", "list", "--names"}, getenv, nil, &out, &stderr); err != nil || out.String() != "shop-a\nshop-b\n" {
		t.Fatalf("profile names: %q, %v", out.String(), err)
	}
	if err := run(context.Background(), []string{"profile", "list", "--json", "--names"}, getenv, nil, &out, &stderr); err == nil {
		t.Fatal("conflicting list formats accepted")
	}
	out.Reset()
	if err := run(context.Background(), []string{"profiles", "--json"}, getenv, nil, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	var summaries []profileSummary
	if err := json.Unmarshal(out.Bytes(), &summaries); err != nil || len(summaries) != 2 || summaries[0].Name != "shop-a" || summaries[0].ExpiresAt == nil || summaries[0].Status != "unexpired" || summaries[1].Name != "shop-b" {
		t.Fatalf("profile summaries: %q, %v", out.String(), err)
	}
	if strings.Contains(out.String(), "a-secret") || strings.Contains(out.String(), "b-secret") {
		t.Fatal("profile list exposed API keys")
	}
	if err := run(context.Background(), []string{"call", "--base-url", server.URL, "--profile", "shop-a", "seller", "SellerInfo"}, getenv, nil, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if got := <-seen; got != "a-id:a-secret" {
		t.Fatalf("wrong credentials: %q", got)
	}
	if err := run(context.Background(), []string{"profile", "add", "--client-id", "x", "--api-key-env", "SHOP_A_KEY", "shop-a"}, getenv, nil, &out, &stderr); err == nil {
		t.Fatal("duplicate profile was accepted")
	}
	if err := run(context.Background(), []string{"profile", "set", "--base-url", server.URL, "--client-id", "new-id", "--api-key-env", "SHOP_A_KEY", "shop-a"}, getenv, nil, &out, &stderr); err != nil {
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
	if err := run(context.Background(), []string{"profiles"}, getenv, nil, &out, &stderr); err != nil || !strings.Contains(out.String(), "shop-a") || strings.Contains(out.String(), "shop-b") {
		t.Fatalf("profiles after remove: %q, %v", out.String(), err)
	}
}

func TestProfileValidationFailureDoesNotSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	getenv := func(key string) string {
		switch key {
		case "OZON_CONFIG":
			return path
		case "BAD_KEY":
			return "bad"
		case "EXPIRED_KEY":
			return "expired"
		case "NO_EXPIRY_KEY":
			return "no-expiry"
		default:
			return ""
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/roles" || (r.Header.Get("Client-Id") != "test-id" && r.Header.Get("Client-Id") != "old-id") {
			t.Errorf("unexpected validation request: %s, %s", r.URL.Path, r.Header.Get("Client-Id"))
		}
		switch r.Header.Get("Api-Key") {
		case "bad":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"message":"Invalid Api-Key"}`)
		case "expired":
			_, _ = io.WriteString(w, `{"expires_at":"2020-01-01T00:00:00Z"}`)
		default:
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	defer server.Close()
	for _, keyEnv := range []string{"BAD_KEY", "EXPIRED_KEY", "NO_EXPIRY_KEY"} {
		var out bytes.Buffer
		err := run(context.Background(), []string{"profile", "add", "--base-url", server.URL, "--client-id", "test-id", "--api-key-env", keyEnv, "new"}, getenv, nil, &out, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "was not saved") {
			t.Fatalf("%s accepted: %v", keyEnv, err)
		}
		if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
			t.Fatalf("%s created a vault: %v", keyEnv, statErr)
		}
	}

	future := time.Now().Add(time.Hour)
	if err := saveVault(path, profileConfig{Profiles: map[string]profileCredentials{
		"existing": {ClientID: "old-id", APIKey: "old-key", ExpiresAt: &future},
	}}); err != nil {
		t.Fatal(err)
	}
	for _, keyEnv := range []string{"BAD_KEY", "EXPIRED_KEY", "NO_EXPIRY_KEY"} {
		err := run(context.Background(), []string{"profile", "set", "--base-url", server.URL, "--client-id", "test-id", "--api-key-env", keyEnv, "existing"}, getenv, nil, io.Discard, io.Discard)
		if err == nil {
			t.Fatalf("%s replaced an existing profile", keyEnv)
		}
		stored, err := loadVault(path)
		if err != nil || stored.Profiles["existing"].APIKey != "old-key" {
			t.Fatalf("%s changed the existing profile: %v", keyEnv, err)
		}
	}
	if err := run(context.Background(), []string{"profile", "verify", "--base-url", server.URL, "existing"}, getenv, nil, io.Discard, io.Discard); err == nil {
		t.Fatal("failed verification unexpectedly updated the profile")
	}
	stored, err := loadVault(path)
	if err != nil || stored.Profiles["existing"].APIKey != "old-key" || stored.Profiles["existing"].ExpiresAt == nil {
		t.Fatalf("failed verification changed the existing profile: %v", err)
	}
}

func TestProfileExpirationAndLegacyVault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	past := time.Now().Add(-time.Hour)
	config := profileConfig{Profiles: map[string]profileCredentials{
		"expired": {ClientID: "id", APIKey: "key", ExpiresAt: &past},
		"legacy":  {ClientID: "id", APIKey: "key"},
	}}
	if err := saveVault(path, config); err != nil {
		t.Fatal(err)
	}
	getenv := func(key string) string {
		if key == "OZON_CONFIG" {
			return path
		}
		return ""
	}
	if _, _, err := credentialsFor("expired", "", getenv); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expired profile was usable: %v", err)
	}
	if _, _, err := credentialsFor("legacy", "", getenv); err != nil {
		t.Fatalf("existing profile without expiration stopped working: %v", err)
	}
	summaries := profileSummaries(config, time.Now())
	if len(summaries) != 2 || summaries[0].Status != "expired" || summaries[1].Status != "unknown" {
		t.Fatalf("profile expiration summaries: %+v", summaries)
	}
	future := time.Now().UTC().Add(24 * time.Hour)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/roles" || r.Header.Get("Client-Id") != "id" || r.Header.Get("Api-Key") != "key" {
			t.Errorf("unexpected verification request")
		}
		_, _ = io.WriteString(w, `{"expires_at":"`+future.Format(time.RFC3339Nano)+`"}`)
	}))
	defer server.Close()
	var out bytes.Buffer
	if err := run(context.Background(), []string{"profile", "verify", "--base-url", server.URL, "legacy"}, getenv, nil, &out, io.Discard); err != nil || !strings.Contains(out.String(), "Profile verified: legacy") {
		t.Fatalf("verify saved profile: %q, %v", out.String(), err)
	}
	updated, err := loadVault(path)
	if err != nil || updated.Profiles["legacy"].ExpiresAt == nil || !updated.Profiles["legacy"].ExpiresAt.Equal(future) {
		t.Fatalf("verify did not save expiration: %v", err)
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

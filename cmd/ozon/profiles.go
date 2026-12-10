package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type profileCredentials struct {
	ClientID  string     `json:"client_id"`
	APIKey    string     `json:"api_key"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type profileConfig struct {
	Profiles map[string]profileCredentials `json:"profiles"`
}

func configPath(override string, getenv func(string) string) (string, error) {
	if override != "" {
		return override, nil
	}
	if path := getenv("OZON_CONFIG"); path != "" {
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}
	return filepath.Join(dir, "ozon", "config.json"), nil
}

func profileNames(config profileConfig) []string {
	names := make([]string, 0, len(config.Profiles))
	for name := range config.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

type profileSummary struct {
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expires_at"`
	Status    string     `json:"status"`
}

func profileSummaries(config profileConfig, now time.Time) []profileSummary {
	summaries := make([]profileSummary, 0, len(config.Profiles))
	for _, name := range profileNames(config) {
		expiresAt := config.Profiles[name].ExpiresAt
		status := "unknown"
		if expiresAt != nil {
			status = "unexpired"
			if !now.Before(*expiresAt) {
				status = "expired"
			}
		}
		summaries = append(summaries, profileSummary{Name: name, ExpiresAt: expiresAt, Status: status})
	}
	return summaries
}

func credentialsFor(profile, override string, getenv func(string) string) (string, string, error) {
	if profile == "" {
		clientID, apiKey := getenv("OZON_CLIENT_ID"), getenv("OZON_API_KEY")
		if clientID == "" || apiKey == "" {
			return "", "", errors.New("OZON_CLIENT_ID and OZON_API_KEY must be set, or select --profile")
		}
		return clientID, apiKey, nil
	}
	path, err := configPath(override, getenv)
	if err != nil {
		return "", "", err
	}
	config, err := loadVault(path)
	if err != nil {
		return "", "", err
	}
	credentials, ok := config.Profiles[profile]
	if !ok {
		return "", "", fmt.Errorf("unknown profile %q (use ozon profile list)", profile)
	}
	if credentials.ClientID == "" || credentials.APIKey == "" {
		return "", "", fmt.Errorf("profile %q needs client_id and api_key", profile)
	}
	if credentials.ExpiresAt != nil && !time.Now().Before(*credentials.ExpiresAt) {
		return "", "", fmt.Errorf("profile %q API key expired at %s; update it with ozon profile set", profile, credentials.ExpiresAt.Format(time.RFC3339))
	}
	return credentials.ClientID, credentials.APIKey, nil
}

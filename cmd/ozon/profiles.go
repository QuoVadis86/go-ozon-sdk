package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

type profileCredentials struct {
	ClientID string `json:"client_id"`
	APIKey   string `json:"api_key"`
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

func readProfiles(path string) (profileConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return profileConfig{}, fmt.Errorf("open profile config %s: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return profileConfig{}, fmt.Errorf("stat profile config %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return profileConfig{}, errors.New("profile config must be a regular file")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return profileConfig{}, fmt.Errorf("profile config %s is readable by others; run chmod 600 on it", path)
	}
	var config profileConfig
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return profileConfig{}, fmt.Errorf("decode profile config: %w", err)
	}
	if err := decoder.Decode(new(interface{})); err != io.EOF {
		return profileConfig{}, errors.New("profile config must contain exactly one JSON object")
	}
	return config, nil
}

func profileNames(config profileConfig) []string {
	names := make([]string, 0, len(config.Profiles))
	for name := range config.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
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
	config, err := readProfiles(path)
	if err != nil {
		return "", "", err
	}
	credentials, ok := config.Profiles[profile]
	if !ok {
		return "", "", fmt.Errorf("unknown profile %q (use ozon profiles)", profile)
	}
	if credentials.ClientID == "" || credentials.APIKey == "" {
		return "", "", fmt.Errorf("profile %q needs client_id and api_key", profile)
	}
	return credentials.ClientID, credentials.APIKey, nil
}

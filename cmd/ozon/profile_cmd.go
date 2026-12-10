package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/term"
)

func secretPrompt(label string, out io.Writer) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return "", errors.New("interactive terminal required; use --client-id and --api-key-env for non-interactive use")
	}
	if _, err := fmt.Fprint(out, label); err != nil {
		return "", err
	}
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(out)
	if err != nil {
		return "", err
	}
	return string(value), nil
}

func inputCredentials(clientID, apiKeyEnv string, getenv func(string) string, promptOut io.Writer) (profileCredentials, error) {
	if clientID == "" {
		var err error
		clientID, err = secretPrompt("Client ID: ", promptOut)
		if err != nil {
			return profileCredentials{}, err
		}
	}
	var apiKey string
	if apiKeyEnv != "" {
		apiKey = getenv(apiKeyEnv)
	} else {
		var err error
		apiKey, err = secretPrompt("API Key: ", promptOut)
		if err != nil {
			return profileCredentials{}, err
		}
	}
	if clientID == "" || apiKey == "" {
		return profileCredentials{}, errors.New("client ID and API key are required")
	}
	return profileCredentials{ClientID: clientID, APIKey: apiKey}, nil
}

func runProfile(ctx context.Context, args []string, getenv func(string) string, stdout, _ io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: ozon profile add|set|list|remove [flags] [name]")
	}
	command := args[0]
	if command != "add" && command != "set" && command != "list" && command != "remove" {
		return fmt.Errorf("unknown profile command %q", command)
	}
	fs := flag.NewFlagSet("profile "+command, flag.ContinueOnError)
	configFile := fs.String("config", "", "profile vault path")
	var clientID, apiKeyEnv, baseURL *string
	var jsonOutput *bool
	if command == "add" || command == "set" {
		clientID = fs.String("client-id", "", "client ID (otherwise prompt)")
		apiKeyEnv = fs.String("api-key-env", "", "environment variable containing the API key (otherwise prompt)")
		baseURL = fs.String("base-url", "", "API base URL")
	} else if command == "list" {
		jsonOutput = fs.Bool("json", false, "show profile names and API key expiration as JSON")
	}
	if helped, err := parseFlags(fs, args[1:], stdout); helped || err != nil {
		return err
	}
	wantsName := command == "add" || command == "set" || command == "remove"
	if (wantsName && fs.NArg() != 1) || (!wantsName && fs.NArg() != 0) {
		return fmt.Errorf("usage: ozon profile %s [flags] [name]", command)
	}
	path, err := configPath(*configFile, getenv)
	if err != nil {
		return err
	}
	_, statErr := os.Stat(path)
	create := os.IsNotExist(statErr)
	if statErr != nil && !create {
		return statErr
	}
	if create && command != "add" && command != "set" {
		return fmt.Errorf("profile vault %s does not exist", path)
	}
	config := profileConfig{Profiles: make(map[string]profileCredentials)}
	if !create {
		config, err = loadVault(path)
		if err != nil {
			return err
		}
	}
	if command == "list" {
		if *jsonOutput {
			return writeJSON(stdout, profileSummaries(config, time.Now()))
		}
		for _, name := range profileNames(config) {
			if _, err := fmt.Fprintln(stdout, name); err != nil {
				return err
			}
		}
		return nil
	}
	name := fs.Arg(0)
	if name == "" {
		return errors.New("profile name cannot be empty")
	}
	if command == "remove" {
		if _, ok := config.Profiles[name]; !ok {
			return fmt.Errorf("unknown profile %q", name)
		}
		delete(config.Profiles, name)
	} else {
		if _, ok := config.Profiles[name]; ok && command == "add" {
			return fmt.Errorf("profile %q already exists; use ozon profile set", name)
		}
		credentials, err := inputCredentials(*clientID, *apiKeyEnv, getenv, stdout)
		if err != nil {
			return err
		}
		expiresAt, err := validateProfileCredentials(ctx, credentials, *baseURL)
		if err != nil {
			return fmt.Errorf("profile %q was not saved: %w", name, err)
		}
		credentials.ExpiresAt = expiresAt
		config.Profiles[name] = credentials
	}
	if err := saveVault(path, config); err != nil {
		return err
	}
	if command != "remove" {
		_, err = fmt.Fprintf(stdout, "Profile saved: %s (API key expires %s)\n", name, config.Profiles[name].ExpiresAt.Format(time.RFC3339Nano))
		return err
	}
	_, err = fmt.Fprintln(stdout, "Profile removed:", name)
	return err
}

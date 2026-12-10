package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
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
		return errors.New("usage: ozon profile add|set|verify|list|remove [flags] [name]")
	}
	command := args[0]
	if command != "add" && command != "set" && command != "verify" && command != "list" && command != "remove" {
		return fmt.Errorf("unknown profile command %q", command)
	}
	fs := flag.NewFlagSet("profile "+command, flag.ContinueOnError)
	configFile := fs.String("config", "", "profile vault path")
	var clientID, apiKeyEnv, baseURL *string
	var jsonOutput, namesOnly *bool
	if command == "add" || command == "set" {
		clientID = fs.String("client-id", "", "client ID (otherwise prompt)")
		apiKeyEnv = fs.String("api-key-env", "", "environment variable containing the API key (otherwise prompt)")
		baseURL = fs.String("base-url", "", "API base URL")
	} else if command == "verify" {
		baseURL = fs.String("base-url", "", "API base URL")
	} else if command == "list" {
		jsonOutput = fs.Bool("json", false, "show profile names and API key expiration as JSON")
		namesOnly = fs.Bool("names", false, "show only profile names")
	}
	if helped, err := parseFlags(fs, args[1:], stdout); helped || err != nil {
		return err
	}
	wantsName := command == "add" || command == "set" || command == "verify" || command == "remove"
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
		if *jsonOutput && *namesOnly {
			return errors.New("--json and --names cannot be used together")
		}
		summaries := profileSummaries(config, time.Now())
		if *jsonOutput {
			return writeJSON(stdout, summaries)
		}
		if *namesOnly {
			for _, summary := range summaries {
				if _, err := fmt.Fprintln(stdout, summary.Name); err != nil {
					return err
				}
			}
			return nil
		}
		return writeProfileTable(stdout, summaries)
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
	} else if command == "verify" {
		credentials, ok := config.Profiles[name]
		if !ok {
			return fmt.Errorf("unknown profile %q", name)
		}
		expiresAt, err := validateProfileCredentials(ctx, credentials, *baseURL)
		if err != nil {
			return fmt.Errorf("profile %q was not updated: %w", name, err)
		}
		credentials.ExpiresAt = expiresAt
		config.Profiles[name] = credentials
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
		verb := "saved"
		if command == "verify" {
			verb = "verified"
		}
		_, err = fmt.Fprintf(stdout, "Profile %s: %s (API key expires %s)\n", verb, name, config.Profiles[name].ExpiresAt.Format(time.RFC3339Nano))
		return err
	}
	_, err = fmt.Fprintln(stdout, "Profile removed:", name)
	return err
}

func writeProfileTable(out io.Writer, summaries []profileSummary) error {
	if len(summaries) == 0 {
		return nil
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tEXPIRES AT (UTC)\tSTATUS")
	for _, summary := range summaries {
		expiration := "-"
		if summary.ExpiresAt != nil {
			expiration = summary.ExpiresAt.UTC().Format(time.RFC3339)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", summary.Name, expiration, summary.Status)
	}
	return w.Flush()
}

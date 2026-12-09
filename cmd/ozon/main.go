// Command ozon calls the typed Ozon Seller SDK from a shell.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strings"
	"time"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
	"golang.org/x/term"
)

var contextType = reflect.TypeOf((*context.Context)(nil)).Elem()
var errorType = reflect.TypeOf((*error)(nil)).Elem()
var version = "dev"

func main() {
	args := os.Args[1:]
	if shouldShowBanner(args, term.IsTerminal(int(os.Stdout.Fd())), term.IsTerminal(int(os.Stderr.Fd()))) {
		fmt.Fprint(os.Stdout, startupBanner)
	}
	if err := run(context.Background(), args, os.Getenv, os.Stdin, os.Stdout, os.Stderr); err != nil {
		_ = writeCLIError(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		usage(stdout)
		return nil
	}
	switch args[0] {
	case "version", "--version":
		if len(args) != 1 {
			return errors.New("usage: ozon version")
		}
		_, err := fmt.Fprintln(stdout, version)
		return err
	case "update":
		return runUpdate(ctx, args[1:], stdout)
	case "list":
		return listCommand(args[1:], stdout, stderr)
	case "find":
		return findCommand(args[1:], stdout)
	case "describe":
		return describe(args[1:], stdout)
	case "config-path":
		if len(args) != 1 {
			return errors.New("usage: ozon config-path")
		}
		path, err := configPath("", getenv)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, path)
		return err
	case "profiles":
		return runProfile(append([]string{"list"}, args[1:]...), getenv, stdout, stderr)
	case "profile":
		return runProfile(args[1:], getenv, stdout, stderr)
	case "call":
		return call(ctx, args[1:], getenv, stdin, stdout, stderr)
	default:
		return fmt.Errorf("unknown command %q (use ozon help)", args[0])
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  ozon version")
	fmt.Fprintln(w, "  ozon update [--check]  (update the installed CLI from GitHub Releases)")
	fmt.Fprintln(w, "  ozon list [service]")
	fmt.Fprintln(w, "  ozon list --json [service]")
	fmt.Fprintln(w, "  ozon find [--limit N] <keywords>  (compact method, request, and response guide)")
	fmt.Fprintln(w, "  ozon describe <service> <method>  (JSON request and response schemas)")
	fmt.Fprintln(w, "  ozon config-path")
	fmt.Fprintln(w, "  ozon profile add|set|list|remove [flags] [name]")
	fmt.Fprintln(w, "  ozon profiles [--config FILE]  (alias for profile list)")
	fmt.Fprintln(w, "  ozon call [flags] <service> <method>")
	fmt.Fprintln(w, "Profile add/set flags: --client-id ID  --api-key-env NAME  --config FILE")
	fmt.Fprintln(w, "Profiles are encrypted with a key derived from this machine and user; no password is needed.")
	fmt.Fprintln(w, "Flags for call: --profile NAME  --config FILE  --input FILE|-  --data JSON  --output FILE  --output-only  --dry-run")
	fmt.Fprintln(w, "                --language RU|EN|TR|zh-Hans  --timeout 30s  --base-url URL")
	fmt.Fprintln(w, "Use --output FILE to save a successful response without creating an empty file on failure.")
	fmt.Fprintln(w, "Set OZON_CLIENT_ID and OZON_API_KEY, or use an encrypted profile. Flags must precede service and method.")
	fmt.Fprintln(w, "AI workflow: find a task, inspect the suggested request/response, then call; use describe for full schemas.")
}

func service(client *ozon.Client, name string) (reflect.Value, string, error) {
	v := reflect.ValueOf(client).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		if strings.EqualFold(t.Field(i).Name, name) {
			return v.Field(i), t.Field(i).Name, nil
		}
	}
	return reflect.Value{}, "", fmt.Errorf("unknown service %q (use ozon list)", name)
}

func list(args []string, out io.Writer) error {
	client := ozon.NewClient("", "", nil)
	v := reflect.ValueOf(client).Elem()
	var selectedName string
	if len(args) == 1 {
		var err error
		v, selectedName, err = service(client, args[0])
		if err != nil {
			return err
		}
	}
	var lines []string
	add := func(name string, svc reflect.Value) {
		t := svc.Type()
		for i := 0; i < t.NumMethod(); i++ {
			m := t.Method(i)
			if !validMethod(svc.Method(i).Type()) {
				continue
			}
			line := name + "." + m.Name
			if m.Type.NumIn() == 3 { // receiver, context, request
				line += " " + m.Type.In(2).String()
			}
			lines = append(lines, line)
		}
	}
	if len(args) == 1 {
		add(selectedName, v)
	} else {
		clientValue := reflect.ValueOf(client).Elem()
		for i := 0; i < clientValue.NumField(); i++ {
			add(clientValue.Type().Field(i).Name, clientValue.Field(i))
		}
	}
	sort.Strings(lines)
	for _, line := range lines {
		if _, err := fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	return nil
}

func validMethod(t reflect.Type) bool {
	if t.NumIn() < 1 || t.NumIn() > 2 || t.In(0) != contextType {
		return false
	}
	if t.NumIn() == 2 && (t.In(1).Kind() != reflect.Ptr || t.In(1).Elem().Kind() != reflect.Struct) {
		return false
	}
	if t.NumOut() < 1 || t.NumOut() > 2 || t.Out(t.NumOut()-1) != errorType {
		return false
	}
	return t.NumOut() == 1 || t.Out(0).Kind() == reflect.Ptr
}

func call(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout, _ io.Writer) error {
	fs := flag.NewFlagSet("call", flag.ContinueOnError)
	input := fs.String("input", "", "JSON file, or - for stdin")
	data := fs.String("data", "", "inline JSON request")
	output := fs.String("output", "", "save a successful JSON response to a new file")
	outputOnly := fs.Bool("output-only", false, "save the response without also printing it (requires --output)")
	dryRun := fs.Bool("dry-run", false, "validate and print the request without calling the API")
	profile := fs.String("profile", getenv("OZON_PROFILE"), "named credential profile")
	configFile := fs.String("config", "", "profile config path")
	language := fs.String("language", "", "response language: RU, EN, TR, zh-Hans")
	timeout := fs.Duration("timeout", 30*time.Second, "request timeout")
	baseURL := fs.String("base-url", "", "API base URL")
	if helped, err := parseFlags(fs, args, stdout); helped || err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return errors.New("usage: ozon call [flags] <service> <method>")
	}
	if *input != "" && *data != "" {
		return errors.New("--input and --data cannot be used together")
	}
	if *dryRun && *output != "" {
		return errors.New("--dry-run and --output cannot be used together")
	}
	if *outputOnly && *output == "" {
		return errors.New("--output-only requires --output")
	}
	if *timeout <= 0 {
		return errors.New("--timeout must be positive")
	}
	lang, err := parseLanguage(*language)
	if err != nil {
		return err
	}
	var clientID, apiKey string
	if !*dryRun {
		clientID, apiKey, err = credentialsFor(*profile, *configFile, getenv)
		if err != nil {
			return err
		}
	}
	client := ozon.NewClient(clientID, apiKey, &ozon.ClientOptions{BaseURL: *baseURL, Timeout: *timeout})
	svc, serviceName, err := service(client, fs.Arg(0))
	if err != nil {
		return err
	}
	methodName := fs.Arg(1)
	for i := 0; i < svc.Type().NumMethod(); i++ {
		if strings.EqualFold(svc.Type().Method(i).Name, methodName) {
			methodName = svc.Type().Method(i).Name
			break
		}
	}
	method := svc.MethodByName(methodName)
	if !method.IsValid() || !validMethod(method.Type()) {
		return fmt.Errorf("unknown method %s.%s (use ozon list %s)", serviceName, fs.Arg(1), serviceName)
	}
	var values []reflect.Value
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	ctx = ozon.WithLanguage(ctx, lang)
	values = append(values, reflect.ValueOf(ctx))
	if method.Type().NumIn() == 2 {
		if *input == "" && *data == "" {
			return fmt.Errorf("%s.%s requires --input or --data (inspect with ozon describe %s %s)", serviceName, fs.Arg(1), serviceName, fs.Arg(1))
		}
		body, err := readInput(*input, *data, stdin)
		if err != nil {
			return err
		}
		if len(bytes.TrimSpace(body)) == 0 || bytes.TrimSpace(body)[0] != '{' {
			return errors.New("request must be a JSON object")
		}
		req := reflect.New(method.Type().In(1).Elem())
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(req.Interface()); err != nil {
			return fmt.Errorf("decode request: %w (inspect with ozon describe %s %s)", err, serviceName, fs.Arg(1))
		}
		if err := decoder.Decode(new(interface{})); err != io.EOF {
			return errors.New("request must contain exactly one JSON value")
		}
		if *dryRun {
			if err := validateSwaggerRequest(body, operationFor(serviceName, methodName)); err != nil {
				return err
			}
		}
		values = append(values, req)
	} else if *input != "" || *data != "" {
		return fmt.Errorf("%s.%s does not accept a request body", serviceName, fs.Arg(1))
	}
	if *dryRun {
		request := json.RawMessage("null")
		if len(values) == 2 {
			encoded, err := json.Marshal(values[1].Interface())
			if err != nil {
				return fmt.Errorf("encode request: %w", err)
			}
			request = encoded
		}
		return writeJSON(stdout, struct {
			Service string          `json:"service"`
			Method  string          `json:"method"`
			Request json.RawMessage `json:"request"`
		}{Service: serviceName, Method: methodName, Request: request})
	}
	var saved *responseOutput
	if *output != "" {
		saved, err = prepareResponseOutput(*output)
		if err != nil {
			return err
		}
		defer saved.cleanup()
	}
	result := method.Call(values)
	if !result[len(result)-1].IsNil() {
		return result[len(result)-1].Interface().(error)
	}
	var response []byte
	if len(result) == 1 {
		response = []byte("{\"ok\":true}\n")
	} else {
		response, err = json.MarshalIndent(result[0].Interface(), "", "  ")
		if err != nil {
			return err
		}
		response = append(response, '\n')
	}
	if saved != nil {
		if err := saved.commit(response); err != nil {
			return err
		}
	}
	if *outputOnly {
		return nil
	}
	_, err = stdout.Write(response)
	return err
}

func readInput(path, data string, stdin io.Reader) ([]byte, error) {
	if data != "" {
		return []byte(data), nil
	}
	var reader io.Reader = stdin
	if path != "-" {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		reader = file
	}
	return io.ReadAll(reader)
}

func parseLanguage(value string) (ozon.Language, error) {
	switch strings.ToLower(value) {
	case "", "default":
		return ozon.LanguageDefault, nil
	case "ru":
		return ozon.LanguageRU, nil
	case "en":
		return ozon.LanguageEN, nil
	case "tr":
		return ozon.LanguageTR, nil
	case "zh-hans":
		return ozon.LanguageZHHans, nil
	default:
		return 0, fmt.Errorf("unsupported language %q", value)
	}
}

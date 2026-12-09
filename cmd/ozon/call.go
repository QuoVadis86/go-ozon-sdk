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
	"strings"
	"time"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
)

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

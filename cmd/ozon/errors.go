package main

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/QuoVadis86/go-ozon-sdk/transport"
)

type cliError struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	StatusCode *int   `json:"status_code,omitempty"`
	Code       *int   `json:"code,omitempty"`
}

func writeCLIError(out io.Writer, err error) error {
	result := struct {
		OK    bool     `json:"ok"`
		Error cliError `json:"error"`
	}{Error: cliError{Type: "cli", Message: err.Error()}}
	var apiErr *transport.APIError
	if errors.As(err, &apiErr) {
		result.Error.Type = "api"
		result.Error.StatusCode = &apiErr.StatusCode
		result.Error.Code = &apiErr.Code
		if apiErr.Message != "" {
			result.Error.Message = apiErr.Message
		}
	}
	return json.NewEncoder(out).Encode(result)
}

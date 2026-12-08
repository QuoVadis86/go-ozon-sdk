package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/QuoVadis86/go-ozon-sdk/transport"
)

func TestStructuredErrors(t *testing.T) {
	for _, tc := range []struct {
		err        error
		kind       string
		statusCode interface{}
		code       interface{}
	}{
		{errors.New("bad argument"), "cli", nil, nil},
		{&transport.APIError{StatusCode: 400, Code: 0, Message: "invalid limit"}, "api", float64(400), float64(0)},
	} {
		var out bytes.Buffer
		if err := writeCLIError(&out, tc.err); err != nil {
			t.Fatal(err)
		}
		var decoded struct {
			OK    bool                   `json:"ok"`
			Error map[string]interface{} `json:"error"`
		}
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.OK || decoded.Error["type"] != tc.kind || decoded.Error["status_code"] != tc.statusCode || decoded.Error["code"] != tc.code {
			t.Fatalf("error JSON: %s", out.String())
		}
	}
}

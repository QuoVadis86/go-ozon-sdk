package main

import (
	"bytes"
	"errors"
	"flag"
	"io"
)

// Keep parser diagnostics out of stderr so errors remain one JSON object.
func parseFlags(fs *flag.FlagSet, args []string, help io.Writer) (bool, error) {
	var output bytes.Buffer
	fs.SetOutput(&output)
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		_, copyErr := io.Copy(help, &output)
		return true, copyErr
	}
	return false, err
}

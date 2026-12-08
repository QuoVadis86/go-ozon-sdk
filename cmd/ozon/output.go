package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type responseOutput struct {
	path string
	temp *os.File
	name string
}

func prepareResponseOutput(path string) (*responseOutput, error) {
	if path == "-" {
		return nil, errors.New("--output requires a file path; stdout is already available")
	}
	if _, err := os.Lstat(path); err == nil {
		return nil, fmt.Errorf("output file %s already exists", path)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".ozon-response-*")
	if err != nil {
		return nil, err
	}
	result := &responseOutput{path: path, temp: temp, name: temp.Name()}
	if err := temp.Chmod(0600); err != nil {
		result.cleanup()
		return nil, err
	}
	return result, nil
}

func (output *responseOutput) commit(data []byte) error {
	if _, err := output.temp.Write(data); err != nil {
		return err
	}
	if err := output.temp.Sync(); err != nil {
		return err
	}
	if err := output.temp.Close(); err != nil {
		return err
	}
	output.temp = nil
	// A hard link publishes the completed file without replacing a path that
	// another process may have created while the API call was in flight.
	if err := os.Link(output.name, output.path); err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("output file %s already exists", output.path)
		}
		return err
	}
	return nil
}

func (output *responseOutput) cleanup() {
	if output.temp != nil {
		_ = output.temp.Close()
	}
	if output.name != "" {
		_ = os.Remove(output.name)
	}
}

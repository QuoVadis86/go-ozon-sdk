package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func installExecutable(path string, binary []byte) error {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("installed CLI is not a regular file")
	}
	staged, err := os.CreateTemp(filepath.Dir(resolved), ".ozon-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	if _, err := staged.Write(binary); err != nil {
		staged.Close()
		return err
	}
	if err := staged.Chmod(info.Mode().Perm()); err != nil {
		staged.Close()
		return err
	}
	if err := staged.Sync(); err != nil {
		staged.Close()
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return os.Rename(staged.Name(), resolved)
	}
	backup := resolved + ".ozon-update-old"
	if err := os.Remove(backup); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove previous update backup: %w", err)
	}
	if err := os.Rename(resolved, backup); err != nil {
		return err
	}
	if err := os.Rename(staged.Name(), resolved); err != nil {
		if rollbackErr := os.Rename(backup, resolved); rollbackErr != nil {
			return fmt.Errorf("install failed: %v; rollback failed: %w", err, rollbackErr)
		}
		return err
	}
	return nil
}

package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	latestReleaseURL   = "https://api.github.com/repos/QuoVadis86/go-ozon-sdk/releases/latest"
	releaseDownloadURL = "https://github.com/QuoVadis86/go-ozon-sdk/releases/download"
	maxReleaseJSON     = 1 << 20
	maxChecksums       = 1 << 20
	maxArchive         = 100 << 20
	maxExecutable      = 100 << 20
)

type updateResult struct {
	Current         string `json:"current"`
	Latest          string `json:"latest"`
	UpdateAvailable bool   `json:"update_available"`
	Updated         bool   `json:"updated"`
}

type updater struct {
	client      *http.Client
	latestURL   string
	downloadURL string
	current     string
	goos        string
	goarch      string
	executable  string
}

func runUpdate(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	checkOnly := fs.Bool("check", false, "check the latest release without installing it")
	if helped, err := parseFlags(fs, args, out); helped || err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: ozon update [--check]")
	}
	if !*checkOnly && version == "dev" {
		return errors.New("self-update requires an installed release binary; download one from GitHub Releases")
	}
	u := updater{
		client:      &http.Client{Timeout: 5 * time.Minute},
		latestURL:   latestReleaseURL,
		downloadURL: releaseDownloadURL,
		current:     version,
		goos:        runtime.GOOS,
		goarch:      runtime.GOARCH,
	}
	if !*checkOnly {
		path, err := os.Executable()
		if err != nil {
			return fmt.Errorf("locate executable: %w", err)
		}
		u.executable = path
	}
	result, err := u.update(ctx, *checkOnly)
	if err != nil {
		return err
	}
	return writeJSON(out, result)
}

func (u updater) update(ctx context.Context, checkOnly bool) (updateResult, error) {
	result := updateResult{Current: u.current}
	if !checkOnly && u.current == "dev" {
		return result, errors.New("self-update requires an installed release binary")
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	data, err := u.fetch(ctx, u.latestURL, maxReleaseJSON)
	if err != nil {
		return result, fmt.Errorf("check latest release: %w", err)
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return result, fmt.Errorf("decode latest release: %w", err)
	}
	latest, err := parseReleaseVersion(release.TagName)
	if err != nil {
		return result, fmt.Errorf("invalid latest release tag %q: %w", release.TagName, err)
	}
	result.Latest = release.TagName
	if u.current == "dev" {
		result.UpdateAvailable = true
	} else {
		current, err := parseReleaseVersion(u.current)
		if err != nil {
			return result, fmt.Errorf("invalid installed version %q: %w", u.current, err)
		}
		result.UpdateAvailable = current.less(latest)
	}
	if checkOnly || !result.UpdateAvailable {
		return result, nil
	}
	archiveName, executableName, err := releaseAssetNames(release.TagName, u.goos, u.goarch)
	if err != nil {
		return result, err
	}
	base := strings.TrimRight(u.downloadURL, "/") + "/" + release.TagName + "/"
	checksums, err := u.fetch(ctx, base+"checksums.txt", maxChecksums)
	if err != nil {
		return result, fmt.Errorf("download checksums: %w", err)
	}
	want, err := checksumFor(checksums, archiveName)
	if err != nil {
		return result, err
	}
	archive, err := u.fetch(ctx, base+archiveName, maxArchive)
	if err != nil {
		return result, fmt.Errorf("download CLI archive: %w", err)
	}
	if got := sha256.Sum256(archive); got != want {
		return result, fmt.Errorf("checksum mismatch for %s", archiveName)
	}
	binary, err := unpackExecutable(archiveName, executableName, archive)
	if err != nil {
		return result, fmt.Errorf("extract CLI archive: %w", err)
	}
	if err := installExecutable(u.executable, binary); err != nil {
		return result, fmt.Errorf("install updated CLI: %w", err)
	}
	result.Updated = true
	return result, nil
}

func (u updater) fetch(ctx context.Context, address string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ozon-cli/"+u.current)
	response, err := u.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", response.StatusCode, address)
	}
	if response.ContentLength > maxBytes {
		return nil, fmt.Errorf("response exceeds %d bytes", maxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("response exceeds %d bytes", maxBytes)
	}
	return data, nil
}

type releaseVersion [3]int

func parseReleaseVersion(value string) (releaseVersion, error) {
	var result releaseVersion
	if !strings.HasPrefix(value, "v") {
		return result, errors.New("expected vMAJOR.MINOR.PATCH")
	}
	parts := strings.Split(value[1:], ".")
	if len(parts) != 3 {
		return result, errors.New("expected vMAJOR.MINOR.PATCH")
	}
	for i, part := range parts {
		if part == "" || strings.Trim(part, "0123456789") != "" {
			return result, errors.New("expected vMAJOR.MINOR.PATCH")
		}
		parsed, err := strconv.Atoi(part)
		if err != nil {
			return result, err
		}
		result[i] = parsed
	}
	return result, nil
}

func (v releaseVersion) less(other releaseVersion) bool {
	for i := range v {
		if v[i] != other[i] {
			return v[i] < other[i]
		}
	}
	return false
}

func releaseAssetNames(tag, goos, goarch string) (string, string, error) {
	if _, err := parseReleaseVersion(tag); err != nil {
		return "", "", err
	}
	if (goos != "linux" && goos != "darwin" && goos != "windows") || (goarch != "amd64" && goarch != "arm64") {
		return "", "", fmt.Errorf("no CLI release for %s/%s", goos, goarch)
	}
	stem := fmt.Sprintf("ozon-%s-%s-%s", tag, goos, goarch)
	if goos == "windows" {
		return stem + ".zip", "ozon.exe", nil
	}
	return stem + ".tar.gz", "ozon", nil
}

func checksumFor(checksums []byte, archiveName string) ([sha256.Size]byte, error) {
	var want [sha256.Size]byte
	found := false
	for _, line := range strings.Split(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || strings.TrimPrefix(strings.TrimPrefix(fields[1], "*"), "./") != archiveName {
			continue
		}
		if found {
			return want, fmt.Errorf("duplicate checksum for %s", archiveName)
		}
		decoded, err := hex.DecodeString(fields[0])
		if err != nil || len(decoded) != sha256.Size {
			return want, fmt.Errorf("invalid checksum for %s", archiveName)
		}
		copy(want[:], decoded)
		found = true
	}
	if !found {
		return want, fmt.Errorf("missing checksum for %s", archiveName)
	}
	return want, nil
}

func unpackExecutable(archiveName, executableName string, archive []byte) ([]byte, error) {
	if strings.HasSuffix(archiveName, ".zip") {
		reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		if len(reader.File) != 1 || reader.File[0].Name != executableName || !reader.File[0].FileInfo().Mode().IsRegular() || reader.File[0].UncompressedSize64 > maxExecutable {
			return nil, errors.New("archive must contain one regular CLI executable")
		}
		file, err := reader.File[0].Open()
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return readExecutable(file)
	}
	if !strings.HasSuffix(archiveName, ".tar.gz") {
		return nil, errors.New("unsupported CLI archive format")
	}
	gzipReader, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	defer gzipReader.Close()
	tarReader := tar.NewReader(gzipReader)
	header, err := tarReader.Next()
	if err != nil {
		return nil, err
	}
	if header.Name != executableName || (header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA) || header.Size > maxExecutable {
		return nil, errors.New("archive must contain one regular CLI executable")
	}
	binary, err := readExecutable(tarReader)
	if err != nil {
		return nil, err
	}
	if _, err := tarReader.Next(); err != io.EOF {
		return nil, errors.New("archive contains unexpected entries")
	}
	return binary, nil
}

func readExecutable(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxExecutable+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxExecutable {
		return nil, errors.New("CLI executable is empty or too large")
	}
	return data, nil
}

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

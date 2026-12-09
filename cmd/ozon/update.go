package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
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

package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReleaseAssetNames(t *testing.T) {
	for _, tc := range []struct {
		goos, goarch, archive, executable string
	}{
		{"darwin", "arm64", "ozon-v1.2.3-darwin-arm64.tar.gz", "ozon"},
		{"linux", "amd64", "ozon-v1.2.3-linux-amd64.tar.gz", "ozon"},
		{"windows", "arm64", "ozon-v1.2.3-windows-arm64.zip", "ozon.exe"},
	} {
		archive, executable, err := releaseAssetNames("v1.2.3", tc.goos, tc.goarch)
		if err != nil || archive != tc.archive || executable != tc.executable {
			t.Fatalf("%s/%s: %q %q %v", tc.goos, tc.goarch, archive, executable, err)
		}
	}
	if _, _, err := releaseAssetNames("v1.2.3", "freebsd", "amd64"); err == nil {
		t.Fatal("unsupported platform accepted")
	}
	if _, err := parseReleaseVersion("v1.2.3-beta"); err == nil {
		t.Fatal("prerelease tag accepted")
	}
}

func TestUnpackWindowsArchive(t *testing.T) {
	archiveName := "ozon-v1.2.3-windows-amd64.zip"
	archive := testCLIArchive(t, archiveName, "ozon.exe", []byte("windows binary"))
	binary, err := unpackExecutable(archiveName, "ozon.exe", archive)
	if err != nil || string(binary) != "windows binary" {
		t.Fatalf("extract zip: %q, %v", binary, err)
	}
}

func TestUpdaterChecksAndInstallsVerifiedArchive(t *testing.T) {
	tag := "v1.2.0"
	archiveName, executableName, err := releaseAssetNames(tag, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skip(err)
	}
	binary := []byte("new test executable")
	archive := testCLIArchive(t, archiveName, executableName, binary)
	hash := sha256.Sum256(archive)
	checksums := fmt.Sprintf("%x  ./%s\n", hash, archiveName)
	assetRequests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_, _ = w.Write([]byte(`{"tag_name":"v1.2.0"}`))
		case "/download/" + tag + "/checksums.txt":
			assetRequests++
			_, _ = w.Write([]byte(checksums))
		case "/download/" + tag + "/" + archiveName:
			assetRequests++
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), executableName)
	if err := os.WriteFile(path, []byte("old test executable"), 0755); err != nil {
		t.Fatal(err)
	}
	u := updater{client: server.Client(), latestURL: server.URL + "/latest", downloadURL: server.URL + "/download", current: "v1.1.0", goos: runtime.GOOS, goarch: runtime.GOARCH, executable: path}
	result, err := u.update(context.Background(), true)
	if err != nil || !result.UpdateAvailable || result.Updated || assetRequests != 0 {
		t.Fatalf("check result: %+v, %v, asset requests %d", result, err, assetRequests)
	}
	result, err = u.update(context.Background(), false)
	if err != nil || !result.Updated || result.Latest != tag || assetRequests != 2 {
		t.Fatalf("update result: %+v, %v, asset requests %d", result, err, assetRequests)
	}
	installed, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(installed, binary) {
		t.Fatalf("installed binary: %q, %v", installed, err)
	}
}

func TestUpdaterChecksumFailurePreservesExecutable(t *testing.T) {
	tag := "v1.2.0"
	archiveName, executableName, err := releaseAssetNames(tag, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skip(err)
	}
	archive := testCLIArchive(t, archiveName, executableName, []byte("new"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/latest":
			_, _ = w.Write([]byte(`{"tag_name":"v1.2.0"}`))
		case strings.HasSuffix(r.URL.Path, "/checksums.txt"):
			_, _ = fmt.Fprintf(w, "%064x  ./%s\n", 0, archiveName)
		default:
			_, _ = w.Write(archive)
		}
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), executableName)
	if err := os.WriteFile(path, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}
	u := updater{client: server.Client(), latestURL: server.URL + "/latest", downloadURL: server.URL + "/download", current: "v1.1.0", goos: runtime.GOOS, goarch: runtime.GOARCH, executable: path}
	if _, err := u.update(context.Background(), false); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("want checksum error, got %v", err)
	}
	installed, err := os.ReadFile(path)
	if err != nil || string(installed) != "old" {
		t.Fatalf("old executable changed: %q, %v", installed, err)
	}
}

func TestUpdaterDoesNotDowngradeOrRedownload(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/latest" {
			t.Errorf("unexpected asset request: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"tag_name":"v1.2.0"}`))
	}))
	defer server.Close()
	u := updater{client: server.Client(), latestURL: server.URL + "/latest", current: "v1.3.0"}
	result, err := u.update(context.Background(), false)
	if err != nil || result.UpdateAvailable || result.Updated || requests != 1 {
		t.Fatalf("newer local version: %+v, %v, requests %d", result, err, requests)
	}
}

func TestDevBuildCannotSelfUpdate(t *testing.T) {
	u := updater{current: "dev"}
	if _, err := u.update(context.Background(), false); err == nil {
		t.Fatal("dev build accepted for self-update")
	}
}

func testCLIArchive(t *testing.T, archiveName, executableName string, binary []byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if strings.HasSuffix(archiveName, ".zip") {
		writer := zip.NewWriter(&buffer)
		file, err := writer.Create(executableName)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(binary); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return buffer.Bytes()
	}
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	if err := tarWriter.WriteHeader(&tar.Header{Name: executableName, Mode: 0755, Size: int64(len(binary))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tarWriter.Write(binary); err != nil {
		t.Fatal(err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

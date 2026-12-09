package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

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

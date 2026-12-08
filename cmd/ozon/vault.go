package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const vaultVersion = 1
const maxVaultBytes = 1 << 20

type vaultFile struct {
	Version    int    `json:"version"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

func readProfileFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open profile vault %s: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("profile vault must be a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxVaultBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxVaultBytes {
		return nil, errors.New("profile vault exceeds 1 MiB")
	}
	return data, nil
}

func loadVault(path string) (profileConfig, error) {
	data, err := readProfileFile(path)
	if err != nil {
		return profileConfig{}, err
	}
	var marker map[string]json.RawMessage
	if err := json.Unmarshal(data, &marker); err != nil {
		return profileConfig{}, fmt.Errorf("decode profile vault: %w", err)
	}
	if _, ok := marker["profiles"]; ok {
		return profileConfig{}, errors.New("profile file is not encrypted")
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			return profileConfig{}, err
		}
		if info.Mode().Perm()&0077 != 0 {
			return profileConfig{}, fmt.Errorf("profile vault %s is readable by others; run chmod 600 on it", path)
		}
	}
	var envelope vaultFile
	if err := json.Unmarshal(data, &envelope); err != nil {
		return profileConfig{}, fmt.Errorf("decode profile vault: %w", err)
	}
	if envelope.Version != vaultVersion {
		return profileConfig{}, fmt.Errorf("unsupported profile vault version %d", envelope.Version)
	}
	nonce, err := base64.StdEncoding.DecodeString(envelope.Nonce)
	if err != nil || len(nonce) != 12 {
		return profileConfig{}, errors.New("invalid profile vault nonce")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(envelope.Ciphertext)
	if err != nil {
		return profileConfig{}, errors.New("invalid profile vault ciphertext")
	}
	key, err := machineKey()
	if err != nil {
		return profileConfig{}, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return profileConfig{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return profileConfig{}, err
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, []byte("ozon-cli-vault-v1"))
	if err != nil {
		return profileConfig{}, errors.New("profile vault cannot be decrypted on this machine and user, or is corrupted")
	}
	var config profileConfig
	if err := json.Unmarshal(plaintext, &config); err != nil {
		return profileConfig{}, errors.New("invalid decrypted profile vault")
	}
	if config.Profiles == nil {
		return profileConfig{}, errors.New("invalid decrypted profile list")
	}
	return config, nil
}

func saveVault(path string, config profileConfig) error {
	plaintext, err := json.Marshal(config)
	if err != nil {
		return err
	}
	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	key, err := machineKey()
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	envelope := vaultFile{
		Version:    vaultVersion,
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(gcm.Seal(nil, nonce, plaintext, []byte("ozon-cli-vault-v1"))),
	}
	data, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".ozon-vault-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if err := temp.Chmod(0600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

// machineKey is stable across CLI reinstalls while the OS machine identity and
// user identity stay the same. Neither identity is secret; this vault only
// protects against casual disclosure of a copied config file.
func machineKey() ([]byte, error) {
	machineID, err := platformMachineID()
	if err != nil {
		return nil, err
	}
	currentUser, err := user.Current()
	if err != nil || currentUser.Uid == "" {
		return nil, errors.New("cannot determine current user identity")
	}
	return deriveMachineKey(machineID, currentUser.Uid), nil
}

func deriveMachineKey(machineID, userID string) []byte {
	sum := sha256.Sum256([]byte("go-ozon-sdk/profile-vault/v1\x00" + machineID + "\x00" + userID))
	return sum[:]
}

func platformMachineID() (string, error) {
	switch runtime.GOOS {
	case "linux":
		for _, path := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
			data, err := os.ReadFile(path)
			if err == nil && strings.TrimSpace(string(data)) != "" {
				return strings.TrimSpace(string(data)), nil
			}
		}
	case "darwin":
		output, err := exec.Command("ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
		if err == nil {
			match := regexp.MustCompile(`"IOPlatformUUID"\s*=\s*"([^"]+)"`).FindSubmatch(output)
			if len(match) == 2 {
				return string(match[1]), nil
			}
		}
	case "windows":
		output, err := exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Cryptography`, "/v", "MachineGuid").Output()
		if err == nil {
			for _, line := range strings.Split(string(output), "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 3 && strings.EqualFold(fields[0], "MachineGuid") {
					return fields[len(fields)-1], nil
				}
			}
		}
	}
	return "", errors.New("cannot determine a stable machine identity on this system")
}
